package printer

import (
	"strings"
	"testing"
	"time"

	"github.com/goopedir/go-impressao/internal/config"
	"github.com/goopedir/go-impressao/internal/models"
)

func caixaFechamentoTeste(cego bool) models.CaixaFechamentoRequest {
	return models.CaixaFechamentoRequest{
		FechamentoCego: cego,
		Computado: []models.CaixaComputadoItem{
			{ID: 10, Descricao: "DINHEIRO", Valor: 150.5},
			{ID: 10, Descricao: "PIX", Valor: 80},
		},
		Lancado: []models.CaixaLancadoItem{
			{ID: 10, Descricao: "DINHEIRO", Valor: 140},
			{ID: 10, Descricao: "PIX", Valor: 80},
		},
	}
}

func TestCaixaFechamentoCegoMostraComputado(t *testing.T) {
	agora := time.Date(2026, 11, 9, 12, 0, 0, 0, time.Local)
	cfg := config.EmpresaParametros{}

	for _, cego := range []bool{false, true} {
		texto := buildFallbackCaixaFechamentoText(caixaFechamentoTeste(cego), cfg, agora, 48)
		for _, esperado := range []string{"PAGAMENTO", "by goopedir.com", "Computado", "Informado", "150,50", "140,00", strings.Repeat("-", 48)} {
			if !strings.Contains(texto, esperado) {
				t.Fatalf("cego=%v: faltou %q:\n%s", cego, esperado, texto)
			}
		}
		escpos := string(buildEscPOSCaixaFechamento(caixaFechamentoTeste(cego), cfg, agora, false, config.PrinterMargins{}, 0, 48))
		if !strings.Contains(escpos, "Computado") || !strings.Contains(escpos, "150,50") || !strings.Contains(escpos, "--------") {
			t.Fatalf("cego=%v: ESC/POS sem computado ou sem tracejado", cego)
		}
	}
}
