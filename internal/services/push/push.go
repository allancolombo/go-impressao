// Package push envia notificação Web Push (VAPID) para os aparelhos inscritos
// no PWA do GooPedir. As inscrições e as chaves ficam no servidor Delphi; aqui
// só gera as chaves e entrega a mensagem ao serviço de push do navegador
// (Google, Apple, Mozilla), que leva até o celular.
package push

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	webpush "github.com/SherClockHolmes/webpush-go"
)

const (
	StatusOK       = "ok"       // entregue ao serviço de push
	StatusExpirada = "expirada" // o navegador cancelou a inscrição: desativar
	StatusFalha    = "falha"    // outro erro: tenta de novo no próximo aviso
)

type Vapid struct {
	Publica string `json:"publica"`
	Privada string `json:"privada"`
	Subject string `json:"subject,omitempty"`
}

type Inscricao struct {
	ID       int    `json:"id"`
	Endpoint string `json:"endpoint"`
	P256dh   string `json:"p256dh"`
	Auth     string `json:"auth"`
}

type Resultado struct {
	ID     int    `json:"id"`
	Status string `json:"status"`
	Erro   string `json:"erro,omitempty"`
}

// Enviador permite trocar o envio real nos testes.
type Enviador func(ctx context.Context, payload []byte, insc Inscricao, vapid Vapid, ttl int) (int, error)

func GerarChaves() (Vapid, error) {
	privada, publica, err := webpush.GenerateVAPIDKeys()
	if err != nil {
		return Vapid{}, err
	}
	return Vapid{Publica: publica, Privada: privada}, nil
}

func (v Vapid) Validar() error {
	if strings.TrimSpace(v.Publica) == "" || strings.TrimSpace(v.Privada) == "" {
		return errors.New("chaves VAPID não informadas")
	}
	return nil
}

func (i Inscricao) Validar() error {
	if !strings.HasPrefix(i.Endpoint, "https://") || len(i.Endpoint) > 2000 {
		return errors.New("endpoint inválido")
	}
	if i.P256dh == "" || i.Auth == "" {
		return errors.New("chaves da inscrição vazias")
	}
	return nil
}

func enviarWebPush(ctx context.Context, payload []byte, insc Inscricao, vapid Vapid, ttl int) (int, error) {
	subject := assuntoVapid(vapid.Subject)
	resp, err := webpush.SendNotificationWithContext(ctx, payload, &webpush.Subscription{
		Endpoint: insc.Endpoint,
		Keys:     webpush.Keys{P256dh: insc.P256dh, Auth: insc.Auth},
	}, &webpush.Options{
		Subscriber:      subject,
		VAPIDPublicKey:  vapid.Publica,
		VAPIDPrivateKey: vapid.Privada,
		TTL:             ttl,
		Urgency:         webpush.UrgencyHigh,
		HTTPClient:      &http.Client{Timeout: 10 * time.Second},
	})
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		corpo, _ := io.ReadAll(io.LimitReader(resp.Body, 300))
		return resp.StatusCode, fmt.Errorf("HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(corpo)))
	}
	return resp.StatusCode, nil
}

// Classificar traduz a resposta do serviço de push no status da inscrição.
func Classificar(status int, err error) (string, string) {
	if status == http.StatusNotFound || status == http.StatusGone {
		return StatusExpirada, ""
	}
	if err != nil {
		return StatusFalha, err.Error()
	}
	return StatusOK, ""
}

// Enviar manda o mesmo payload para todas as inscrições, em paralelo.
func Enviar(ctx context.Context, envio Enviador, vapid Vapid, inscricoes []Inscricao, payload []byte, ttl int) []Resultado {
	if envio == nil {
		envio = enviarWebPush
	}
	if ttl <= 0 {
		ttl = 15 * 60
	}
	resultados := make([]Resultado, len(inscricoes))
	var wg sync.WaitGroup
	for i, insc := range inscricoes {
		if err := insc.Validar(); err != nil {
			resultados[i] = Resultado{ID: insc.ID, Status: StatusExpirada, Erro: err.Error()}
			continue
		}
		wg.Add(1)
		go func(i int, insc Inscricao) {
			defer wg.Done()
			status, err := envio(ctx, payload, insc, vapid, ttl)
			st, msg := Classificar(status, err)
			resultados[i] = Resultado{ID: insc.ID, Status: st, Erro: msg}
		}(i, insc)
	}
	wg.Wait()
	return resultados
}

// O webpush-go já põe "mailto:" na frente de tudo que não for https.
// Mandar com "mailto:" vira "mailto:mailto:..." no token, e a Apple recusa
// (403 BadJwtToken); o Google aceita, por isso só o iPhone falhava.
func assuntoVapid(assunto string) string {
	assunto = strings.TrimSpace(assunto)
	if assunto == "" {
		return "contato@goopedir.com"
	}
	if len(assunto) >= 7 && strings.EqualFold(assunto[:7], "mailto:") {
		return strings.TrimSpace(assunto[7:])
	}
	return assunto
}
