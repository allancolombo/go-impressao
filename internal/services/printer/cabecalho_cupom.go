//go:build windows

package printer

import (
	"github.com/goopedir/go-impressao/internal/config"
	"github.com/goopedir/go-impressao/internal/services/cabecalho"
)

// appendCabecalhoEmpresa imprime o cabeçalho com o layout da tela
// /config/cabecalho (logo + informações escolhidas) como imagem. Devolve false
// quando não há layout ativo ou o desenho falha: aí o chamador segue com o
// cabeçalho de texto de sempre.
func appendCabecalhoEmpresa(buf *[]byte, empresaCfg config.EmpresaParametros, widthDots int) bool {
	cmd, ok := cabecalhoRaster(empresaCfg, widthDots)
	if !ok {
		return false
	}
	*buf = append(*buf, cmd...)
	return true
}

func cabecalhoRaster(empresaCfg config.EmpresaParametros, widthDots int) ([]byte, bool) {
	if !empresaCfg.Cabecalho.Ativo {
		return nil, false
	}
	img, err := cabecalho.Render(empresaCfg, empresaCfg.Cabecalho, widthDots)
	if err != nil {
		return nil, false
	}
	// Layout sem nenhuma informação marcada: cabeçalho vazio de propósito
	return cabecalho.EscPOS(img), true
}
