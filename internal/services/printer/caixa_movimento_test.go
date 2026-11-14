package printer

import (
	"strings"
	"testing"
	"time"

	"github.com/goopedir/go-impressao/internal/config"
	"github.com/goopedir/go-impressao/internal/models"
)

func TestCaixaFechamentoDetalhaSangriaESuprimento(t *testing.T) {
	agora := time.Date(2026, 11, 14, 12, 0, 0, 0, time.Local)
	cfg := config.EmpresaParametros{}
	req := caixaFechamentoTeste(false)
	req.Sangria = []models.CaixaSangriaItem{
		{Descricao: "Pagamento gás", Valor: 120},
		{Descricao: "Motoboy João", Valor: 35.5},
	}
	req.Suprimento = []models.CaixaSangriaItem{
		{Descricao: "Troco inicial", Valor: 200},
	}

	esperado := []string{"SANGRIAS", "PAGAMENTO GAS", "120,00", "MOTOBOY JOAO", "35,50", "155,50", "SUPRIMENTOS", "TROCO INICIAL", "200,00"}

	texto := buildFallbackCaixaFechamentoText(req, cfg, agora, 48)
	escpos := string(buildEscPOSCaixaFechamento(req, cfg, agora, false, config.PrinterMargins{}, 576, 48))
	for _, trecho := range esperado {
		if !strings.Contains(texto, trecho) {
			t.Errorf("texto sem %q:\n%s", trecho, texto)
		}
		if !strings.Contains(escpos, trecho) {
			t.Errorf("ESC/POS sem %q", trecho)
		}
	}

	semMovimento := buildFallbackCaixaFechamentoText(caixaFechamentoTeste(false), cfg, agora, 48)
	if strings.Contains(semMovimento, "SANGRIAS") || strings.Contains(semMovimento, "SUPRIMENTOS") {
		t.Fatalf("caixa sem sangria/suprimento não deve imprimir as seções:\n%s", semMovimento)
	}
}
