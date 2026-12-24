package printer

import (
	"encoding/json"
	"math"
	"testing"

	"github.com/goopedir/go-impressao/internal/models"
)

// Caixa 14 da Viapian Rincão (22/11/2026): pagamentos somam 6.856,41 e o
// rodapé antigo dava 6.822,02 (serviço contado duas vezes, sem taxa de entrega).
func TestCalcTotaisCaixaBateComPagamentos(t *testing.T) {
	var c models.CaixaComputadoItem
	js := `{"valorMesa":5652.44,"valorVemBuscar":475,"valorDelivery":647.97,"taxaEntrega":81,"servico":46.61}`
	if err := json.Unmarshal([]byte(js), &c); err != nil {
		t.Fatal(err)
	}
	tot := calcTotaisCaixa(c)
	casos := []struct {
		nome       string
		got, quero float64
	}{
		{"mesa", tot.mesa, 5605.83},
		{"servico", tot.servico, 46.61},
		{"retirada", tot.retirada, 475},
		{"entrega", tot.entrega, 728.97},
		{"total", tot.total, 6856.41},
		{"soma das linhas", tot.mesa + tot.servico + tot.retirada + tot.entrega, 6856.41},
	}
	for _, cs := range casos {
		if math.Abs(cs.got-cs.quero) > 0.005 {
			t.Errorf("%s = %.2f, esperado %.2f", cs.nome, cs.got, cs.quero)
		}
	}
}

func TestCalcTotaisCaixaSemTaxaEntregaNoJSON(t *testing.T) {
	tot := calcTotaisCaixa(models.CaixaComputadoItem{ValorMesa: 100, ValorDelivery: 50})
	if tot.total != 150 || tot.mesa != 100 || tot.servico != 0 {
		t.Errorf("totais inesperados: %+v", tot)
	}
}
