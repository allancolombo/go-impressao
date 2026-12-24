package handlers

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/goopedir/go-impressao/internal/models"
	"github.com/goopedir/go-impressao/internal/services"
	printerpkg "github.com/goopedir/go-impressao/internal/services/printer"
)

// Tempo em que um uuid já impresso é lembrado.
const documentoUUIDValidade = 24 * time.Hour

type documentoSituacao int

const (
	documentoLiberado documentoSituacao = iota
	documentoImprimindo
	documentoJaImpresso
)

// documentoUUIDs evita imprimir duas vezes o mesmo pedido. Não usa o
// JobStore.MarkUUID porque lá o uuid fica preso mesmo quando a impressão falha.
type documentoUUIDs struct {
	mu sync.Mutex
	// Hora em que imprimiu; zero enquanto a impressão está em andamento.
	impressos map[string]time.Time
}

// reserva libera a impressão e prende o uuid até o conclui. Sem uuid não há
// controle.
func (d *documentoUUIDs) reserva(uuid string, agora time.Time) (documentoSituacao, time.Time) {
	if uuid == "" {
		return documentoLiberado, time.Time{}
	}
	d.mu.Lock()
	defer d.mu.Unlock()

	for u, em := range d.impressos {
		if !em.IsZero() && agora.Sub(em) >= documentoUUIDValidade {
			delete(d.impressos, u)
		}
	}
	if em, existe := d.impressos[uuid]; existe {
		if em.IsZero() {
			return documentoImprimindo, time.Time{}
		}
		return documentoJaImpresso, em
	}
	if d.impressos == nil {
		d.impressos = make(map[string]time.Time)
	}
	d.impressos[uuid] = time.Time{}
	return documentoLiberado, time.Time{}
}

// conclui guarda o uuid impresso ou o solta, para poder tentar de novo.
func (d *documentoUUIDs) conclui(uuid string, impresso bool, agora time.Time) {
	if uuid == "" {
		return
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if impresso {
		d.impressos[uuid] = agora
		return
	}
	delete(d.impressos, uuid)
}

// handleDocumento imprime um cupom avulso montado pela tela
// (POST /impressao/documento), como o canhoto da comissão.
func (h *ImpressaoHandler) handleDocumento(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if r.Method != http.MethodPost {
		writeJSONError(w, http.StatusMethodNotAllowed, "método não permitido")
		return
	}

	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "não foi possível ler o corpo da requisição")
		return
	}
	if len(body) == 0 {
		writeJSONError(w, http.StatusBadRequest, "corpo da requisição vazio")
		return
	}

	var req models.DocumentoRequest
	if err := json.Unmarshal(body, &req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "JSON inválido: verifique a sintaxe")
		return
	}
	req.Normalize()
	if err := req.Validate(); err != nil {
		writeJSONError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}

	if !req.ImprimirAgora {
		writeJSON(w, http.StatusOK, map[string]any{"status": "pendente"})
		return
	}

	uuid := strings.ToLower(req.UUID)
	situacao, impressoEm := h.documentos.reserva(uuid, time.Now())
	switch situacao {
	case documentoJaImpresso:
		writeJSON(w, http.StatusOK, map[string]any{
			"status":      "ok",
			"repetido":    true,
			"impresso_em": impressoEm.Format(time.RFC3339),
		})
		return
	case documentoImprimindo:
		writeJSONError(w, http.StatusConflict, "este documento ainda está sendo impresso")
		return
	}
	impresso := false
	defer func() { h.documentos.conclui(uuid, impresso, time.Now()) }()

	registrar := func(status services.PrintStatus, erro string) {
		if h.history == nil {
			return
		}
		resumo := "DOCUMENTO"
		if req.Titulo != "" {
			resumo += " • " + strings.ToUpper(req.Titulo)
		}
		_ = h.history.Add(services.HistoryRecord{
			Status:            status,
			Erro:              erro,
			Canal:             "documento",
			Tipo:              "documento",
			Usuario:           req.Operador,
			ImpressoraWindows: req.Driver,
			Resumo:            resumo,
			Payload: models.ImpressaoCozinhaRequest{
				Tipo:       "documento",
				Usuario:    req.Operador,
				Driver:     req.Driver,
				Impressora: "documento",
			},
		})
	}

	ctx, cancel := printerpkg.DefaultPrintContext()
	defer cancel()
	if err := h.printer.PrintDocumento(ctx, req); err != nil {
		registrar(services.StatusErro, err.Error())
		writeJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	impresso = true
	registrar(services.StatusImpresso, "")

	writeJSON(w, http.StatusOK, map[string]any{
		"status":      "ok",
		"impresso_em": time.Now().Format(time.RFC3339),
	})
}
