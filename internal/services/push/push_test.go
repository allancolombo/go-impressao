package push

import (
	"context"
	"errors"
	"testing"
)

func TestGerarChaves(t *testing.T) {
	v, err := GerarChaves()
	if err != nil {
		t.Fatal(err)
	}
	if v.Validar() != nil || len(v.Publica) < 80 {
		t.Fatalf("chaves inválidas: %+v", v)
	}
}

func TestEnviarClassificaCadaInscricao(t *testing.T) {
	falso := func(_ context.Context, _ []byte, insc Inscricao, _ Vapid, _ int) (int, error) {
		switch insc.ID {
		case 1:
			return 201, nil
		case 2:
			return 410, errors.New("gone")
		default:
			return 500, errors.New("erro do serviço")
		}
	}
	insc := func(id int) Inscricao {
		return Inscricao{ID: id, Endpoint: "https://fcm.googleapis.com/x", P256dh: "a", Auth: "b"}
	}
	res := Enviar(context.Background(), falso, Vapid{Publica: "p", Privada: "q"},
		[]Inscricao{insc(1), insc(2), insc(3), {ID: 4, Endpoint: "http://inseguro"}}, []byte("{}"), 0)

	esperado := []string{StatusOK, StatusExpirada, StatusFalha, StatusExpirada}
	for i, r := range res {
		if r.Status != esperado[i] {
			t.Fatalf("inscrição %d: esperado %s, veio %s (%s)", r.ID, esperado[i], r.Status, r.Erro)
		}
	}
}

func TestAssuntoVapidSemMailtoDuplicado(t *testing.T) {
	casos := map[string]string{
		"":                          "contato@goopedir.com",
		"mailto:loja@goopedir.com":  "loja@goopedir.com",
		"MAILTO: loja@goopedir.com": "loja@goopedir.com",
		"https://goopedir.com":      "https://goopedir.com",
	}
	for entrada, esperado := range casos {
		if obtido := assuntoVapid(entrada); obtido != esperado {
			t.Errorf("assuntoVapid(%q) = %q, esperado %q", entrada, obtido, esperado)
		}
	}
}
