package handlers

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func chamaDocumento(h *ImpressaoHandler, metodo, corpo string) *httptest.ResponseRecorder {
	mux := http.NewServeMux()
	h.Register(mux)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, httptest.NewRequest(metodo, "/impressao/documento", strings.NewReader(corpo)))
	return w
}

func TestDocumentoValidaRequisicao(t *testing.T) {
	const valido = `{"driver":"CAIXA","modelo":"80mm","titulo":"Teste","linhas":[{"tipo":"texto","texto":"Oi"}]}`
	casos := []struct {
		nome, metodo, corpo string
		status              int
	}{
		{"options", http.MethodOptions, "", http.StatusNoContent},
		{"get", http.MethodGet, "", http.StatusMethodNotAllowed},
		{"vazio", http.MethodPost, "", http.StatusBadRequest},
		{"json inválido", http.MethodPost, "{", http.StatusBadRequest},
		{"sem linhas", http.MethodPost, `{"driver":"CAIXA","modelo":"80mm","titulo":"Teste"}`, http.StatusUnprocessableEntity},
		{"sem imprimir_agora", http.MethodPost, valido, http.StatusOK},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			if w := chamaDocumento(&ImpressaoHandler{}, c.metodo, c.corpo); w.Code != c.status {
				t.Fatalf("status = %d, esperado %d: %s", w.Code, c.status, w.Body.String())
			}
		})
	}
}
