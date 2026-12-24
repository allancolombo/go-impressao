//go:build windows

package printer

import (
	"strings"
	"testing"
	"time"

	"github.com/goopedir/go-impressao/internal/config"
	"github.com/goopedir/go-impressao/internal/models"
)

func TestMontarLinhasDocumentoViasECampos(t *testing.T) {
	req := models.DocumentoRequest{
		Titulo:   "Recibo",
		Operador: "Ana",
		Linhas: []models.DocumentoLinha{
			{Tipo: models.DocLinhaTitulo, Texto: "RECIBO DE PAGAMENTO"},
			{Tipo: models.DocLinhaValor, Texto: "Cliente", Valor: "João"},
			{Tipo: models.DocLinhaCampo, Texto: "Dinheiro"},
			{Tipo: models.DocLinhaAssinatura, Texto: "Cliente"},
		},
		Vias: []string{"1a via - Cliente", "2a via - Caixa"},
	}
	req.Normalize()
	if err := req.Validate(); err != nil {
		t.Fatalf("validate: %v", err)
	}
	cols := documentoCols(576, 48)
	vias := montarLinhasDocumento(req, config.EmpresaParametros{Nome: "Loja Teste"}, time.Date(2026, 11, 20, 10, 0, 0, 0, time.Local), cols)
	if len(vias) != 2 {
		t.Fatalf("esperava 2 vias, veio %d", len(vias))
	}
	texto := buildFallbackDocumentoText(vias, cols)
	for _, esperado := range []string{"LOJA TESTE", "RECIBO DE PAGAMENTO", "Joao", "Dinheiro ___", "1a via - Cliente", "2a via - Caixa", "Operador: Ana"} {
		if !strings.Contains(strings.ToUpper(texto), strings.ToUpper(esperado)) {
			t.Errorf("faltou %q em:\n%s", esperado, texto)
		}
	}
	for _, v := range vias {
		for _, l := range v {
			if len(l.texto) > cols {
				t.Errorf("linha maior que %d colunas: %q", cols, l.texto)
			}
		}
	}
	if payload := buildEscPOSDocumento(vias, false, config.PrinterMargins{}, 576, cols); len(payload) == 0 {
		t.Fatal("payload vazio")
	}
}

func TestDocumentoRequestTipoInvalido(t *testing.T) {
	req := models.DocumentoRequest{Titulo: "x", Linhas: []models.DocumentoLinha{{Tipo: "qrcode"}}}
	req.Normalize()
	if err := req.Validate(); err == nil {
		t.Fatal("tipo desconhecido deveria falhar")
	}
}
