package handlers

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func chamaDocumento(h *ImpressaoHandler, metodo, corpo string) *httptest.ResponseRecorder {
	mux := http.NewServeMux()
	h.Register(mux)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, httptest.NewRequest(metodo, "/impressao/documento", strings.NewReader(corpo)))
	return w
}

func TestDocumentoValidaRequisicao(t *testing.T) {
	const valido = `{"driver":"CAIXA","modelo":"80mm","linhas":[{"tipo":"texto","texto":"Oi"}]}`
	casos := []struct {
		nome, metodo, corpo string
		status              int
	}{
		{"options", http.MethodOptions, "", http.StatusNoContent},
		{"get", http.MethodGet, "", http.StatusMethodNotAllowed},
		{"vazio", http.MethodPost, "", http.StatusBadRequest},
		{"json inválido", http.MethodPost, "{", http.StatusBadRequest},
		{"sem linhas", http.MethodPost, `{"driver":"CAIXA","modelo":"80mm"}`, http.StatusUnprocessableEntity},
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

// O handler do teste não tem impressora: se tentasse imprimir, quebraria.
func TestDocumentoNaoRepeteUUID(t *testing.T) {
	const corpo = `{"imprimir_agora":true,"uuid":"ABC-123","driver":"CAIXA","modelo":"80mm","linhas":[{"tipo":"texto","texto":"Oi"}]}`
	h := &ImpressaoHandler{}

	h.documentos.reserva("abc-123", time.Now())
	if w := chamaDocumento(h, http.MethodPost, corpo); w.Code != http.StatusConflict {
		t.Fatalf("em andamento: status = %d, esperado 409", w.Code)
	}

	h.documentos.conclui("abc-123", true, time.Now())
	w := chamaDocumento(h, http.MethodPost, corpo)
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"repetido":true`) {
		t.Fatalf("já impresso: status = %d, corpo = %s", w.Code, w.Body.String())
	}
}

func TestDocumentoUUIDs(t *testing.T) {
	var d documentoUUIDs
	agora := time.Now()
	confere := func(uuid string, em time.Time, esperado documentoSituacao) {
		t.Helper()
		if s, _ := d.reserva(uuid, em); s != esperado {
			t.Fatalf("reserva(%q) = %d, esperado %d", uuid, s, esperado)
		}
	}

	confere("a", agora, documentoLiberado)
	d.conclui("a", false, agora) // falhou: pode tentar de novo
	confere("a", agora, documentoLiberado)
	d.conclui("a", true, agora)
	confere("a", agora, documentoJaImpresso)
	confere("b", agora, documentoLiberado)
	confere("a", agora.Add(documentoUUIDValidade), documentoLiberado)

	confere("", agora, documentoLiberado)
	d.conclui("", true, agora)
	confere("", agora, documentoLiberado)
}
