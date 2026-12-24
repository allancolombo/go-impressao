package services

import (
	"strings"
	"testing"
	"time"

	"github.com/goopedir/go-impressao/internal/models"
)

func reqExpedicao(posicao string) models.ImpressaoCozinhaRequest {
	r := models.ImpressaoCozinhaRequest{
		Tipo:         "Retirada 12",
		Usuario:      "Caixa",
		Driver:       "Driver",
		Impressora:   "Cozinha",
		QRCod:        "https://loja.local/expedicao?c=K7M4PQ2X",
		QRCodTexto:   "K7M4PQ2X",
		QRCodPosicao: posicao,
		Produtos:     []models.Produto{{Nome: "X-Burger", Quantidade: 1}},
	}
	r.Normalize()
	return r
}

func TestFormatComandaCozinha_CodigoExpedicaoNoTopo(t *testing.T) {
	when := time.Date(2026, 11, 21, 19, 0, 0, 0, time.Local)
	for _, cols := range []int{29, 32, 42, 48} {
		got := NewFormatter().FormatComandaCozinhaWithCols(reqExpedicao(""), when, cols)
		linhas := strings.Split(strings.TrimRight(got, "\n"), "\n")
		if strings.TrimSpace(linhas[1]) != "COMANDA K7M4PQ2X" {
			t.Fatalf("cols=%d: código devia vir logo depois do cabeçalho, veio %q", cols, linhas[1])
		}
		for _, l := range linhas {
			if runeLen(l) > cols {
				t.Fatalf("cols=%d: linha passou da largura: %q", cols, l)
			}
		}
	}
}

func TestFormatComandaCozinha_CodigoExpedicaoNoRodape(t *testing.T) {
	when := time.Date(2026, 11, 21, 19, 0, 0, 0, time.Local)
	got := NewFormatter().FormatComandaCozinhaWithCols(reqExpedicao("rodape"), when, 48)
	linhas := strings.Split(strings.TrimRight(got, "\n"), "\n")
	if strings.TrimSpace(linhas[len(linhas)-1]) != "COMANDA K7M4PQ2X" {
		t.Fatalf("código devia ser a última linha, veio %q", linhas[len(linhas)-1])
	}
	if strings.Count(got, "K7M4PQ2X") != 1 {
		t.Fatalf("código devia sair uma vez só:\n%s", got)
	}
}

func TestFormatComandaCozinha_SemQRNaoMudaNada(t *testing.T) {
	when := time.Date(2026, 11, 21, 19, 0, 0, 0, time.Local)
	r := reqExpedicao("")
	r.QRCod = ""
	got := NewFormatter().FormatComandaCozinhaWithCols(r, when, 48)
	if strings.Contains(got, "COMANDA") {
		t.Fatalf("sem qrcod não sai o código:\n%s", got)
	}
}
