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

func TestCaixaPagamentoJuntaSangriaNoDinheiro(t *testing.T) {
	req := models.CaixaFechamentoRequest{
		Computado: []models.CaixaComputadoItem{
			{Descricao: "DINHEIRO", Valor: 300},
			{Descricao: "PIX", Valor: 100},
		},
		Lancado: []models.CaixaLancadoItem{
			{Descricao: "DINHEIRO", Valor: 200},
			{Descricao: "PIX", Valor: 100},
			{Descricao: "SANGRIA", Valor: 90},
			{Descricao: "SUPRIMENTO", Valor: -10},
		},
		Sangria: []models.CaixaSangriaItem{
			{Descricao: "PEQUENA", Valor: 20},
			{Descricao: "GRANDE", Valor: 70},
		},
	}
	linhas := caixaPagamentoLinhas(req)
	if len(linhas) != 2 {
		t.Fatalf("sangria e suprimento não podem virar forma de pagamento: %+v", linhas)
	}
	if linhas[0].desc != "DINHEIRO" || linhas[0].computado != 300 || linhas[0].informado != 280 {
		t.Fatalf("informado do dinheiro deve ser 200 + 90 - 10: %+v", linhas[0])
	}
	texto := strings.Join(caixaPagamentoTexto(req, 48), "\n")
	if !strings.Contains(texto, "Computado") || !strings.Contains(texto, "Informado") || strings.Contains(texto, "SANGRIA") {
		t.Fatalf("tabela de pagamento inesperada:\n%s", texto)
	}
	secoes := caixaMovimentoSecoes(req)
	if len(secoes) != 1 || secoes[0].linhas[0].desc != "GRANDE" {
		t.Fatalf("sangrias devem sair do maior para o menor: %+v", secoes)
	}
}

func TestFmtMilhar(t *testing.T) {
	casos := map[float64]string{0: "0,00", 520.5: "520,50", 1000: "1.000,00", 10000: "10.000,00", 1234567.891: "1.234.567,89"}
	for v, esperado := range casos {
		if got := fmtAmountMilhar(v); got != esperado {
			t.Fatalf("%v: veio %q, esperado %q", v, got, esperado)
		}
	}
	if fmtMoneyMilhar(10000) != "R$ 10.000,00" {
		t.Fatal("fmtMoneyMilhar")
	}
}

func TestCaixaDiferenca(t *testing.T) {
	casos := []struct {
		comp, inf float64
		quero     string
	}{
		{6856.41, 6861.12, "+R$ 4,71 (+0,07%)"},
		{1000, 950, "-R$ 50,00 (-5,00%)"},
		{100, 100, "R$ 0,00 (0,00%)"},
		{0, 20, "+R$ 20,00"},
	}
	for _, c := range casos {
		if got := caixaDiferenca(c.comp, c.inf); got != c.quero {
			t.Errorf("caixaDiferenca(%.2f, %.2f) = %q, esperado %q", c.comp, c.inf, got, c.quero)
		}
	}
}

func TestCaixaPagamentoTextoTemDiferencaAbaixoDoTotal(t *testing.T) {
	req := models.CaixaFechamentoRequest{
		Computado: []models.CaixaComputadoItem{{Descricao: "PIX", Valor: 2009.59}},
		Lancado:   []models.CaixaLancadoItem{{Descricao: "PIX", Valor: 1720.70}},
	}
	for _, cols := range []int{32, 42, 48} {
		linhas := caixaPagamentoTexto(req, cols)
		ult := linhas[len(linhas)-1]
		if !strings.HasPrefix(linhas[len(linhas)-2], "Total") || !strings.HasPrefix(ult, "Diferenca") ||
			!strings.HasSuffix(ult, "-R$ 288,89 (-14,38%)") || len(ult) != cols {
			t.Errorf("cols %d: linha de diferenca inesperada:\n%s", cols, strings.Join(linhas, "\n"))
		}
	}
}
