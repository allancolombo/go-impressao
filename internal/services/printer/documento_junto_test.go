//go:build windows

package printer

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/goopedir/go-impressao/internal/config"
	"github.com/goopedir/go-impressao/internal/models"
)

// O que as telas da comissão e do fiado mandam.
func TestDocumentoCanhotoEFiado(t *testing.T) {
	for _, b := range []struct{ dots, max int }{{384, 32}, {576, 48}} {
		req := models.DocumentoRequest{Titulo: "x", Operador: "Carlos", SemCabecalho: true, Linhas: []models.DocumentoLinha{
			{Tipo: "titulo", Texto: "JOÃO DA CONCEIÇÃO"},
			{Tipo: "valor", Texto: "  2x Hamburguer artesanal com queijo e bacon", Valor: "R$\u00a050,00"},
			{Tipo: "texto", Texto: "    sem cebola"},
			{Tipo: "valor", Texto: "Cliente", Valor: "Maria Aparecida dos Santos Oliveira Ferreira de Souza"},
			{Tipo: "destaque", Texto: "TOTAL", Valor: "R$\u00a060,00"},
			{Tipo: "assinatura", Texto: "Assinatura"},
		}}
		req.Normalize()
		cols := documentoCols(b.dots, b.max)
		vias := montarLinhasDocumento(req, config.EmpresaParametros{}, time.Now(), cols)
		txt := buildFallbackDocumentoText(vias, cols)
		t.Logf("\n%s", txt)
		for _, l := range strings.Split(txt, "\n") {
			if len(l) > cols {
				t.Errorf("passa de %d: %q", cols, l)
			}
		}
		for _, q := range []string{"R$ 50,00\n", "  2x Hamb", "\n    sem cebola", "R$ 60,00\n", "Operador: Carlos"} {
			if !strings.Contains(txt, q) {
				t.Errorf("faltou %q", q)
			}
		}
		if !strings.Contains(strings.Join(strings.Fields(txt), " "), "Maria Aparecida dos Santos Oliveira Ferreira de Souza") {
			t.Error("valor comprido cortado")
		}
		if !bytes.Contains(buildEscPOSDocumento(vias, false, config.PrinterMargins{}, b.dots, cols), append([]byte{0x1B, 0x45, 1, 0x1D, 0x21, 1}, "TOTAL"...)) {
			t.Error("total sem altura dupla")
		}
	}
}
