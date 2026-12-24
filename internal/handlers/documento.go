package handlers

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/goopedir/go-impressao/internal/models"
	"github.com/goopedir/go-impressao/internal/services"
	printerpkg "github.com/goopedir/go-impressao/internal/services/printer"
)

// handleDocumento imprime um cupom avulso (POST /impressao/documento): colinha
// do fechamento, recibo do fiado e outros textos montados pela tela.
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

	if h.reenvioJaImpresso(w, "documento", req.UUID) {
		return
	}

	registrar := func(status services.PrintStatus, erro string) {
		if h.history == nil {
			return
		}
		j, _ := json.MarshalIndent(req, "", "  ")
		_ = h.history.Add(services.HistoryRecord{
			Status:            status,
			Erro:              erro,
			Canal:             "documento",
			Tipo:              "documento",
			Usuario:           req.Operador,
			ImpressoraWindows: req.Driver,
			Resumo:            strings.ToUpper(req.Titulo),
			TextoImpressao:    string(j),
			Payload: models.ImpressaoCozinhaRequest{
				Tipo:       "documento",
				Usuario:    req.Operador,
				Driver:     req.Driver,
				Impressora: "documento",
				UUID:       req.UUID,
			},
		})
	}

	ctx, cancel := printerpkg.DefaultPrintContext()
	defer cancel()
	if err := h.printer.PrintDocumento(ctx, req); err != nil {
		h.liberarReenvio("documento", req.UUID)
		registrar(services.StatusErro, err.Error())
		writeJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	registrar(services.StatusImpresso, "")

	writeJSON(w, http.StatusOK, map[string]any{
		"status":      "ok",
		"impresso_em": time.Now().Format(time.RFC3339),
	})
}
