package printer

import "github.com/goopedir/go-impressao/internal/models"

// totaisCaixa são as linhas do rodapé do fechamento de caixa.
type totaisCaixa struct {
	mesa     float64 // mesa sem a taxa de serviço
	servico  float64
	retirada float64
	entrega  float64 // entrega com a taxa de entrega
	total    float64
}

// calcTotaisCaixa monta o rodapé a partir do que o servidor manda.
// valorMesa e valorVemBuscar já vêm com o serviço (valor_total_pedido);
// valorDelivery vem sem a taxa de entrega (valor_pedido). O total tem de
// bater com a soma dos pedidos do caixa, igual ao total computado dos
// pagamentos.
func calcTotaisCaixa(c models.CaixaComputadoItem) totaisCaixa {
	t := totaisCaixa{
		mesa:     float64(c.ValorMesa),
		servico:  float64(c.Servico),
		retirada: float64(c.ValorVemBuscar),
		entrega:  float64(c.ValorDelivery) + float64(c.TaxaEntrega),
	}
	t.total = t.mesa + t.retirada + t.entrega
	// O serviço é de mesa: tira da linha de mesa para não contar duas vezes.
	if t.servico > 0 && t.servico <= t.mesa {
		t.mesa -= t.servico
	} else {
		t.servico = 0
	}
	return t
}
