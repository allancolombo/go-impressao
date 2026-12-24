package printer

import (
	"fmt"
	"math"
	"sort"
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
		itens := append([]models.CaixaSangriaItem(nil), f.itens...)
		if f.titulo == "SANGRIAS" {
			sort.SliceStable(itens, func(i, j int) bool {
				return float64(itens[i].Valor) > float64(itens[j].Valor)
			})
		}
		for _, it := range itens {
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

type caixaPagamentoLinha struct {
	desc      string
	computado float64
	informado float64
}

func ehDescricaoDinheiro(desc string) bool {
	return strings.Contains(desc, "DINHEIRO")
}

// Formas de pagamento do fechamento, uma linha por forma com o computado e o
// informado lado a lado. Sangria e suprimento não saem como forma de
// pagamento: o que saiu da gaveta (sangria) volta para o DINHEIRO informado e
// o suprimento (que entrou com o contado) sai dele. As sangrias continuam na
// seção própria.
func caixaPagamentoLinhas(req models.CaixaFechamentoRequest) []caixaPagamentoLinha {
	linhas := make([]caixaPagamentoLinha, 0, len(req.Computado)+len(req.Lancado))
	indice := map[string]int{}
	obter := func(desc string) *caixaPagamentoLinha {
		if i, ok := indice[desc]; ok {
			return &linhas[i]
		}
		indice[desc] = len(linhas)
		linhas = append(linhas, caixaPagamentoLinha{desc: desc})
		return &linhas[len(linhas)-1]
	}

	comp := append([]models.CaixaComputadoItem(nil), req.Computado...)
	sort.SliceStable(comp, func(i, j int) bool {
		return float64(comp[i].Valor) > float64(comp[j].Valor)
	})
	for _, it := range comp {
		desc := strings.ToUpper(sanitizeOneLineASCII(it.Descricao))
		if strings.TrimSpace(desc) == "" {
			continue
		}
		obter(desc).computado += float64(it.Valor)
	}

	inf := append([]models.CaixaLancadoItem(nil), req.Lancado...)
	sort.SliceStable(inf, func(i, j int) bool {
		return float64(inf[i].Valor) > float64(inf[j].Valor)
	})
	extraDinheiro := 0.0
	for _, it := range inf {
		desc := strings.ToUpper(sanitizeOneLineASCII(it.Descricao))
		if strings.TrimSpace(desc) == "" {
			continue
		}
		if desc == "SANGRIA" || desc == "SUPRIMENTO" {
			extraDinheiro += float64(it.Valor)
			continue
		}
		obter(desc).informado += float64(it.Valor)
	}
	if extraDinheiro != 0 {
		alvo := ""
		for _, l := range linhas {
			if ehDescricaoDinheiro(l.desc) {
				alvo = l.desc
				break
			}
		}
		if alvo == "" {
			alvo = "DINHEIRO"
		}
		obter(alvo).informado += extraDinheiro
	}
	return linhas
}

func caixaPagamentoLarguras(cols int) (nameW, moneyW int, comR bool) {
	if cols >= 42 {
		moneyW, comR = 13, true
	} else {
		moneyW = 10
	}
	nameW = cols - 2*moneyW - 2
	if nameW < 6 {
		nameW = 6
	}
	return nameW, moneyW, comR
}

// Texto da tabela PAGAMENTO (sem o título): cabeçalho, uma linha por forma e
// o total (com um tracejado antes). O computado sai mesmo no fechamento às cegas.
func caixaPagamentoTexto(req models.CaixaFechamentoRequest, cols int) []string {
	linhas := caixaPagamentoLinhas(req)
	nameW, moneyW, comR := caixaPagamentoLarguras(cols)
	dinheiro := func(v float64) string {
		if comR {
			return fmtMoneyMilhar(v)
		}
		return fmtAmountMilhar(v)
	}
	var saida []string
	var totalComp, totalInf float64
	linha := func(nome, comp, inf string) string {
		return padRightASCII(truncASCII(nome, nameW), nameW) + " " + padLeftASCII(comp, moneyW) + " " + padLeftASCII(inf, moneyW)
	}
	saida = append(saida, linha("Descricao", "Computado", "Informado"))
	for _, l := range linhas {
		totalComp += l.computado
		totalInf += l.informado
		saida = append(saida, linha(l.desc, dinheiro(l.computado), dinheiro(l.informado)))
	}
	saida = append(saida, strings.Repeat("-", cols))
	saida = append(saida, linha("Total", dinheiro(totalComp), dinheiro(totalInf)))
	saida = append(saida, leftRightASCII("Diferenca", caixaDiferenca(totalComp, totalInf), cols))
	return saida
}

// Diferença entre o informado e o computado, com sinal e percentual sobre o
// computado: "+R$ 4,71 (+0,07%)" quando sobrou, "-R$ 5,00 (-0,07%)" quando
// faltou. Sem computado não há base para o percentual.
func caixaDiferenca(computado, informado float64) string {
	dif := math.Round((informado-computado)*100) / 100
	sinal := ""
	switch {
	case dif > 0:
		sinal = "+"
	case dif < 0:
		sinal = "-"
	}
	s := sinal + "R$ " + fmtAmountMilhar(math.Abs(dif))
	if computado != 0 {
		pct := math.Abs(dif) / math.Abs(computado) * 100
		s += " (" + sinal + strings.Replace(fmt.Sprintf("%.2f", pct), ".", ",", 1) + "%)"
	}
	return s
}

// Valor com separador de milhar: 1.000,00 / 10.000,00
func fmtAmountMilhar(v float64) string {
	neg := v < 0
	if neg {
		v = -v
	}
	partes := strings.SplitN(fmt.Sprintf("%.2f", v), ".", 2)
	inteiro := partes[0]
	var b strings.Builder
	for i, c := range inteiro {
		if i > 0 && (len(inteiro)-i)%3 == 0 {
			b.WriteByte('.')
		}
		b.WriteRune(c)
	}
	s := b.String() + "," + partes[1]
	if neg {
		s = "-" + s
	}
	return s
}

func fmtMoneyMilhar(v float64) string {
	if v < 0 {
		v = 0
	}
	return "R$ " + fmtAmountMilhar(v)
}
