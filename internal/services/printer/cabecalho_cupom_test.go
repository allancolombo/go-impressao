//go:build windows

package printer

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/goopedir/go-impressao/internal/config"
	"github.com/goopedir/go-impressao/internal/models"
	"github.com/goopedir/go-impressao/internal/services/cabecalho"
)

var rasterCmd = []byte{0x1D, 0x76, 0x30, 0x00}

func empresaComLayout(ativo bool) config.EmpresaParametros {
	c := config.DefaultCabecalhoConfig()
	c.Ativo = ativo
	c.Largura80.MostrarIE = false
	c.Largura58.MostrarIE = false
	return config.EmpresaParametros{Nome: "Loja Teste", CNPJ: "11.222.333/0001-44", IE: "999", Cabecalho: c}
}

func TestConferenciaUsaCabecalhoConfigurado(t *testing.T) {
	cfg := config.DefaultConferenciaConfig()
	req := models.ConferenciaRequest{Mesa: "Mesa 1"}

	payload, text := buildConferenciaJob(req, empresaComLayout(true), time.Now(), false, config.PrinterMargins{}, 576, 48, 47, cfg)
	if !bytes.Contains(payload, rasterCmd) {
		t.Fatal("conferência com layout ativo deveria imprimir o cabeçalho como imagem")
	}
	if bytes.Contains(payload, []byte("CNPJ: 11.222.333")) {
		t.Fatal("com layout ativo o CNPJ vai dentro da imagem, não em texto")
	}
	// Texto puro (fallback) segue a escolha de campos: sem IE
	if !strings.Contains(text, "CNPJ: 11.222.333/0001-44") || strings.Contains(text, "IE: 999") {
		t.Fatalf("fallback não respeitou os campos:\n%s", text)
	}

	payload, _ = buildConferenciaJob(req, empresaComLayout(false), time.Now(), false, config.PrinterMargins{}, 576, 48, 47, cfg)
	if bytes.Contains(payload, rasterCmd) || !bytes.Contains(payload, []byte("IE: 999")) {
		t.Fatal("sem layout ativo o cabeçalho de texto antigo deveria continuar")
	}
}

// O raster impresso é exatamente a imagem do preview, nas duas larguras.
func TestCabecalhoImpressoIgualAoPreview(t *testing.T) {
	e := empresaComLayout(true)
	for _, maxDots := range []int{576, 384} {
		w := maxDots - 8
		if w != cabecalho.LarguraDots(maxDots == 384) {
			t.Fatalf("largura do preview (%d) diferente da impressa (%d)", cabecalho.LarguraDots(maxDots == 384), w)
		}
		img, err := cabecalho.Render(e, e.Cabecalho, w)
		if err != nil {
			t.Fatal(err)
		}
		var buf []byte
		if !appendCabecalhoEmpresa(&buf, e, w) {
			t.Fatal("layout ativo deveria imprimir")
		}
		if !bytes.Equal(buf, cabecalho.EscPOS(img)) {
			t.Fatalf("largura %d: impresso diferente do preview", maxDots)
		}
	}
}

func TestCaixaECuponsUsamCabecalhoConfigurado(t *testing.T) {
	e := empresaComLayout(true)
	if p := buildEscPOSSangria(models.SangriaRequest{Valor: 10}, e, time.Now(), false, config.PrinterMargins{}, 384, 32); !bytes.Contains(p, rasterCmd) {
		t.Fatal("sangria sem o cabeçalho configurado")
	}
	if p := buildEscPOSCaixaFechamento(models.CaixaFechamentoRequest{}, e, time.Now(), false, config.PrinterMargins{}, 576, 48); !bytes.Contains(p, rasterCmd) {
		t.Fatal("fechamento sem o cabeçalho configurado")
	}
	if p := buildEscPOSCupomTicket(&models.ConferenciaCupom{Codigo: "X"}, e, false, config.PrinterMargins{}, 576, 47, config.DefaultConferenciaConfig()); !bytes.Contains(p, rasterCmd) {
		t.Fatal("cupom de desconto sem o cabeçalho configurado")
	}

	req := models.DocumentoRequest{Titulo: "Recibo", Linhas: []models.DocumentoLinha{{Tipo: models.DocLinhaTexto, Texto: "Oi"}}}
	req.Normalize()
	cols := documentoCols(576, 48)
	vias := montarLinhasDocumento(req, e, time.Now(), cols)
	p := buildEscPOSDocumento(vias, false, config.PrinterMargins{}, 576, cols)
	if !bytes.Contains(p, rasterCmd) || bytes.Contains(p, []byte("Loja Teste")) {
		t.Fatal("documento deveria trocar as linhas de texto do cabeçalho pela imagem")
	}
	if txt := buildFallbackDocumentoText(vias, cols); !strings.Contains(txt, "Loja Teste") {
		t.Fatalf("fallback do documento sem o nome:\n%s", txt)
	}
}
