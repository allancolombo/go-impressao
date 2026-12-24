package handlers

import (
	"context"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"time"

	"github.com/goopedir/go-impressao/internal/services/push"
)

// PushHandler entrega a notificação do PWA (aviso ao garçom). Quem guarda as
// inscrições e as chaves é o servidor Delphi (modulos/push).
type PushHandler struct {
	logger *log.Logger
	envio  push.Enviador
}

func NewPushHandler(logger *log.Logger) *PushHandler {
	return &PushHandler{logger: logger}
}

// Register registra as rotas:
// - POST /push/vapid   gera um par de chaves VAPID
// - POST /push/enviar  { vapid, inscricoes, dados, ttl } -> { resultados }
func (h *PushHandler) Register(mux *http.ServeMux) {
	mux.HandleFunc("/push/vapid", h.handleVapid)
	mux.HandleFunc("/push/enviar", h.handleEnviar)
}

func (h *PushHandler) handleVapid(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSONError(w, http.StatusMethodNotAllowed, "método não permitido")
		return
	}
	chaves, err := push.GerarChaves()
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "não foi possível gerar as chaves")
		return
	}
	writeJSON(w, http.StatusOK, chaves)
}

type pushEnviarRequest struct {
	Vapid      push.Vapid       `json:"vapid"`
	Inscricoes []push.Inscricao `json:"inscricoes"`
	Dados      json.RawMessage  `json:"dados"`
	TTL        int              `json:"ttl"`
}

func (h *PushHandler) handleEnviar(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSONError(w, http.StatusMethodNotAllowed, "método não permitido")
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil || len(body) == 0 {
		writeJSONError(w, http.StatusBadRequest, "corpo da requisição vazio")
		return
	}
	var req pushEnviarRequest
	if err := json.Unmarshal(body, &req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "JSON inválido: verifique a sintaxe")
		return
	}
	if err := req.Vapid.Validar(); err != nil {
		writeJSONError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	if len(req.Inscricoes) == 0 {
		writeJSON(w, http.StatusOK, map[string]any{"resultados": []push.Resultado{}})
		return
	}
	if len(req.Dados) == 0 {
		req.Dados = json.RawMessage("{}")
	}

	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()
	resultados := push.Enviar(ctx, h.envio, req.Vapid, req.Inscricoes, req.Dados, req.TTL)
	for _, res := range resultados {
		if res.Status == push.StatusFalha && h.logger != nil {
			h.logger.Printf("push: inscrição %d falhou: %s", res.ID, res.Erro)
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"resultados": resultados})
}
