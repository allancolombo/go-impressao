package printer

import (
	"bytes"
	"testing"

	"github.com/goopedir/go-impressao/internal/config"
)

// GS ( k ... 1 P 0: guarda os dados do QR Code
var qrStore = []byte{0x31, 0x50, 0x30}

func TestBuildEscPOSText_QRNoTopoSaiAntesDoCabecalho(t *testing.T) {
	text := "RETIRADA 12\nCOMANDA K7M4PQ2X\n\n1Un - X-BURGER\n"
	buf := buildEscPOSText(text, ComandaQR{Conteudo: "https://x/expedicao?c=K7M4PQ2X", Posicao: "TOPO"}, false, config.PrinterMargins{}, config.LogoConfig{}, nil, 576)
	qr := bytes.Index(buf, qrStore)
	cab := bytes.Index(buf, []byte("RETIRADA 12"))
	if qr < 0 || cab < 0 || qr > cab {
		t.Fatalf("QR devia vir antes do cabeçalho (qr=%d cabecalho=%d)", qr, cab)
	}
}

func TestBuildEscPOSText_QRNoRodapeSaiDepoisDoTexto(t *testing.T) {
	text := "RETIRADA 12\n\n1Un - X-BURGER\nCOMANDA K7M4PQ2X\n"
	buf := buildEscPOSText(text, ComandaQR{Conteudo: "https://x/expedicao?c=K7M4PQ2X", Posicao: "RODAPE"}, false, config.PrinterMargins{}, config.LogoConfig{}, nil, 384)
	qr := bytes.Index(buf, qrStore)
	cod := bytes.Index(buf, []byte("COMANDA K7M4PQ2X"))
	corte := bytes.LastIndex(buf, []byte{0x1D, 0x56})
	if qr < 0 || cod < 0 || qr < cod || qr > corte {
		t.Fatalf("QR devia vir depois do texto e antes do corte (qr=%d texto=%d corte=%d)", qr, cod, corte)
	}
}

func TestBuildEscPOSText_SemQR(t *testing.T) {
	buf := buildEscPOSText("RETIRADA 12\n", ComandaQR{}, false, config.PrinterMargins{}, config.LogoConfig{}, nil, 576)
	if bytes.Contains(buf, []byte{0x1D, 0x28, 0x6B}) {
		t.Fatal("sem conteúdo não pode mandar comando de QR")
	}
}
