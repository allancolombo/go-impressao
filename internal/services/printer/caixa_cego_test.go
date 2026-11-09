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

func TestCaixaFechamentoCegoOcultaComputado(t *testing.T) {
	agora := time.Date(2026, 11, 9, 12, 0, 0, 0, time.Local)
	cfg := config.EmpresaParametros{}

	normal := buildFallbackCaixaFechamentoText(caixaFechamentoTeste(false), cfg, agora, 48)
	if !strings.Contains(normal, "COMPUTADO") || !strings.Contains(normal, "150,50") {
		t.Fatalf("fechamento normal deveria mostrar o computado:\n%s", normal)
	}

	cego := buildFallbackCaixaFechamentoText(caixaFechamentoTeste(true), cfg, agora, 48)
	if strings.Contains(cego, "COMPUTADO") || strings.Contains(cego, "150,50") {
		t.Fatalf("fechamento às cegas não pode mostrar o computado:\n%s", cego)
	}
	if !strings.Contains(cego, "INFORMADO") || !strings.Contains(cego, "140,00") {
		t.Fatalf("fechamento às cegas deve manter o informado:\n%s", cego)
	}

	escpos := string(buildEscPOSCaixaFechamento(caixaFechamentoTeste(true), cfg, agora, false, config.PrinterMargins{}, 0, 48))
	if strings.Contains(escpos, "COMPUTADO") || strings.Contains(escpos, "150,50") {
		t.Fatal("ESC/POS às cegas não pode mostrar o computado")
	}
}
