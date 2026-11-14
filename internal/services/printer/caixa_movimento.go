package printer

import (
	"strings"

	"github.com/goopedir/go-impressao/internal/models"
)

type caixaMovimentoLinha struct {
	desc  string
	valor float64
}

type caixaMovimentoSecao struct {
	titulo string
	linhas []caixaMovimentoLinha
	total  float64
}

// Sangrias e suprimentos do caixa, um por linha (descrição e valor).
// Seção sem lançamento não sai na impressão.
func caixaMovimentoSecoes(req models.CaixaFechamentoRequest) []caixaMovimentoSecao {
	fontes := []struct {
		titulo string
		itens  []models.CaixaSangriaItem
	}{
		{"SANGRIAS", req.Sangria},
		{"SUPRIMENTOS", req.Suprimento},
	}

	secoes := make([]caixaMovimentoSecao, 0, len(fontes))
	for _, f := range fontes {
		if len(f.itens) == 0 {
			continue
		}
		sec := caixaMovimentoSecao{titulo: f.titulo}
		for _, it := range f.itens {
			desc := strings.ToUpper(sanitizeOneLineASCII(it.Descricao))
			if strings.TrimSpace(desc) == "" {
				desc = "SEM DESCRICAO"
			}
			v := float64(it.Valor)
			sec.total += v
			sec.linhas = append(sec.linhas, caixaMovimentoLinha{desc: desc, valor: v})
		}
		secoes = append(secoes, sec)
	}
	return secoes
}
