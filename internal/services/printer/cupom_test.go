//go:build windows

package printer

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/goopedir/go-impressao/internal/config"
	"github.com/goopedir/go-impressao/internal/models"
)

func TestWriteFallbackCupom_ImprimeCamposDoCupom(t *testing.T) {
	c := &models.ConferenciaCupom{
		Titulo:    "10% off na entrega",
		Descricao: "no seu próximo pedido",
		Codigo:    "uucg",
		Site:      "hamburgueria.goopedir.com",
		QRCode:    "https://hamburgueria.goopedir.com/cupom/UUCG",
		Validade:  "2026-11-30",
		Mensagem:  "Volte sempre, Carlos!",
	}

	var b strings.Builder
	writeFallbackCupom(&b, c, 47)
	got := b.String()

	for _, want := range []string{
		"10% OFF NA ENTREGA",
		"no seu proximo pedido",
		"Use o codigo no site",
		"hamburgueria.goopedir.com:",
		"UUCG",
		"Oferta valida no seu proximo pedido",
		"ate 30/11/2026",
		"Confira as regras no site.",
		"Volte sempre, Carlos!",
		". . . .",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("esperava %q no cupom, got:\n%s", want, got)
		}
	}
}

func TestWriteFallbackCupom_SemCodigoNaoImprime(t *testing.T) {
	var b strings.Builder
	writeFallbackCupom(&b, &models.ConferenciaCupom{Titulo: "10% OFF"}, 47)
	writeFallbackCupom(&b, nil, 47)
	if b.Len() != 0 {
		t.Fatalf("cupom sem codigo nao deveria imprimir, got:\n%s", b.String())
	}
}

func TestAppendEscPOSCupom_ImprimeQRCode(t *testing.T) {
	c := &models.ConferenciaCupom{Codigo: "UUCG", QRCode: "https://x.com/c/UUCG", Validade: "30/11/2026"}
	var buf []byte
	appendEscPOSCupom(&buf, c, 47, conferenciaFontStyle{})
	if !bytes.Contains(buf, []byte{0x1D, 0x76, 0x30, 0x00}) {
		t.Fatalf("esperava o QR Code como raster (GS v 0) no payload")
	}
	if !bytes.Contains(buf, []byte("ate 30/11/2026")) {
		t.Fatalf("esperava a validade no payload")
	}
}

func TestWriteFallbackCupom_QuadroFechado(t *testing.T) {
	c := &models.ConferenciaCupom{Titulo: "10% OFF", Codigo: "UUCG", QRCode: "https://x.com/c/UUCG", Mensagem: "Volte sempre!"}
	for _, cols := range []int{47, 32} {
		var b strings.Builder
		writeFallbackCupom(&b, c, cols)
		lines := strings.Split(strings.Trim(b.String(), "\n"), "\n")
		w := cupomFrameWidth(cols)
		if lines[0] != cupomBorderLine(w) || lines[len(lines)-1] != cupomBorderLine(w) {
			t.Fatalf("cols=%d: esperava borda pontilhada em cima e embaixo, got:\n%s", cols, b.String())
		}
		if !strings.HasPrefix(lines[0], ". .") || !strings.HasSuffix(lines[0], ". .") || len(lines[0]) != w {
			t.Fatalf("cols=%d: borda deveria ter %d colunas com ponto nas pontas, got %q", cols, w, lines[0])
		}
		for _, l := range lines[1 : len(lines)-1] {
			if len(l) != w || l[0] != ':' || l[w-1] != ':' {
				t.Fatalf("cols=%d: linha fora do quadro: %q", cols, l)
			}
		}
	}
}

func conferenciaComCupom() models.ConferenciaRequest {
	return models.ConferenciaRequest{
		Tipo: "Delivery", Sequencial: 10, Modelo: "80mm", TotalProdutos: 10, TotalGeral: 10,
		Itens: []models.ConferenciaItem{{Produtos: []models.Produto{{Nome: "X-Burger", Quantidade: 1, ValorTotal: 10}}}},
		Cupom: &models.ConferenciaCupom{Titulo: "10% OFF", Codigo: "UUCG"},
	}
}

func TestBuildConferenciaJob_CupomJuntoNaMesmaVia(t *testing.T) {
	cfg := config.DefaultConferenciaConfig()
	payload, text := buildConferenciaJob(conferenciaComCupom(), config.EmpresaParametros{Nome: "Loja"}, time.Now(), false, config.PrinterMargins{}, 576, 48, 47, cfg)
	if n := bytes.Count(payload, []byte{0x1D, 0x56, 0x42, 0x00}); n != 1 {
		t.Fatalf("cupom junto deveria ter 1 corte, got %d", n)
	}
	if strings.Count(text, "UUCG") != 1 {
		t.Fatalf("esperava o cupom uma vez no texto, got:\n%s", text)
	}
}

func TestBuildConferenciaJob_CupomSeparadoEmTicketProprio(t *testing.T) {
	cfg := config.DefaultConferenciaConfig()
	cfg.CupomSeparado = true
	cfg.Vias = 2
	payload, text := buildConferenciaJob(conferenciaComCupom(), config.EmpresaParametros{Nome: "Loja"}, time.Now(), false, config.PrinterMargins{}, 576, 48, 47, cfg)

	cut := []byte{0x1D, 0x56, 0x42, 0x00}
	if n := bytes.Count(payload, cut); n != 3 {
		t.Fatalf("esperava 2 vias + 1 ticket do cupom (3 cortes), got %d", n)
	}
	ultimoTicket := payload[bytes.LastIndex(payload[:len(payload)-len(cut)], cut)+len(cut):]
	if bytes.Count(payload, []byte("UUCG")) != 1 || !bytes.Contains(ultimoTicket, []byte("UUCG")) {
		t.Fatalf("o cupom deveria sair uma vez só, no último ticket")
	}
	if strings.Count(text, "UUCG") != 1 {
		t.Fatalf("esperava o cupom uma vez no texto, got:\n%s", text)
	}
}

func TestBuildConferenciaJob_CupomSeparadoSemCupomNaoImprimeTicket(t *testing.T) {
	cfg := config.DefaultConferenciaConfig()
	cfg.CupomSeparado = true
	req := conferenciaComCupom()
	req.Cupom = nil
	payload, _ := buildConferenciaJob(req, config.EmpresaParametros{Nome: "Loja"}, time.Now(), false, config.PrinterMargins{}, 576, 48, 47, cfg)
	if n := bytes.Count(payload, []byte{0x1D, 0x56, 0x42, 0x00}); n != 1 {
		t.Fatalf("sem cupom deveria imprimir só a conferencia, got %d cortes", n)
	}
}

func cupomAvulso() models.ConferenciaCupom {
	return models.ConferenciaCupom{
		Titulo:    "10% OFF NA ENTREGA",
		Descricao: "no seu proximo pedido para entrega",
		Codigo:    "BEMVINDODEZPORCENTO",
		Site:      "hamburgueria.goopedir.com",
		QRCode:    "https://hamburgueria.goopedir.com/cupom/BEMVINDODEZPORCENTO",
		Validade:  "2026-11-30",
		Mensagem:  "Obrigado pela preferencia!",
	}
}

// Em 56mm (29 a 32 colunas) e em 80mm o quadro não pode estourar a largura,
// o código não pode quebrar no meio e a validade não pode sair partida.
func TestWriteFallbackCupom_CabeEm56e80mm(t *testing.T) {
	c := cupomAvulso()
	for _, cols := range []int{29, 31, 32, 42, 47, 48} {
		var b strings.Builder
		writeFallbackCupom(&b, &c, cols)
		got := b.String()
		w := cupomFrameWidth(cols)
		for _, l := range strings.Split(strings.Trim(got, "\n"), "\n") {
			if len(l) != w {
				t.Fatalf("cols=%d: linha com %d colunas (esperado %d): %q", cols, len(l), w, l)
			}
		}
		if !strings.Contains(got, "BEMVINDODEZPORCENTO") {
			t.Fatalf("cols=%d: código quebrado no meio:\n%s", cols, got)
		}
		if !strings.Contains(got, "ate 30/11/2026") {
			t.Fatalf("cols=%d: validade ausente:\n%s", cols, got)
		}
		for _, l := range cupomValidadeLinhas(&c, w-4) {
			if len(l) > w-4 {
				t.Fatalf("cols=%d: linha da validade não cabe: %q", cols, l)
			}
		}
		if len(cupomChamadaQR(w-4)) > w-4 {
			t.Fatalf("cols=%d: chamada do QR não cabe", cols)
		}
	}
}

func TestCupomCodigoSize(t *testing.T) {
	if got := cupomCodigoSize("UUCG", 27); got != 0x11 {
		t.Fatalf("código curto deveria sair em largura+altura dupla, got %#x", got)
	}
	if got := cupomCodigoSize("BEMVINDODEZPORCENTO", 27); got != 0x01 {
		t.Fatalf("código longo em 56mm deveria sair só em altura dupla, got %#x", got)
	}
}

func TestAppendEscPOSCupom_QRCabeEm56mm(t *testing.T) {
	c := cupomAvulso()
	for _, cols := range []int{29, 31} {
		var buf []byte
		appendEscPOSCupom(&buf, &c, cols, conferenciaFontStyle{})
		if !bytes.Contains(buf, []byte{0x1D, 0x76, 0x30, 0x00}) {
			t.Fatalf("cols=%d: esperava o QR Code como raster (GS v 0)", cols)
		}
	}
}

func TestBuildCuponsLote_UmTicketPorCopia(t *testing.T) {
	req := models.CuponsRequest{Modelo: "56mm", Quantidade: 3, Cupons: []models.ConferenciaCupom{cupomAvulso(), {Titulo: "ENTREGA GRATIS", Codigo: "FRETE"}}}
	payload, text := buildCuponsLote(req, config.EmpresaParametros{Nome: "Loja"}, false, config.PrinterMargins{}, 384, 31, config.DefaultConferenciaConfig())
	if n := bytes.Count(payload, []byte{0x1D, 0x56, 0x42, 0x00}); n != 6 {
		t.Fatalf("esperava 6 cortes (2 cupons x 3), got %d", n)
	}
	if n := strings.Count(text, "FRETE"); n != 3 {
		t.Fatalf("esperava o cupom FRETE 3 vezes no texto, got %d", n)
	}
}
