//go:build windows

package printer

import (
	"bytes"
	"strings"
	"testing"

	"github.com/goopedir/go-impressao/internal/config"
	"github.com/goopedir/go-impressao/internal/models"
)

func acessoGarcomExemplo() models.AcessoGarcomRequest {
	return models.AcessoGarcomRequest{
		Driver:      "COZINHA",
		Modelo:      "80mm",
		Nome:        "João",
		Usuario:     "JOAO",
		Senha:       "4821",
		WifiNome:    "Lanchonete Clientes",
		WifiSenha:   "senha 123",
		WifiQRCode:  "WIFI:T:WPA;S:Lanchonete Clientes;P:senha 123;;",
		LoginURL:    "http://192.168.0.10/login",
		LoginQRCode: "http://192.168.0.10/login?acesso=eyJ1IjoiSk9BTyIsInMiOiI0ODIxIiwidCI6ImFiYyJ9",
	}
}

func TestBuildEscPOSAcessoGarcom_DoisQRCodes(t *testing.T) {
	for _, modelo := range []struct {
		dots, cols int
	}{{576, 48}, {384, 32}} {
		buf := buildEscPOSAcessoGarcom(acessoGarcomExemplo(), config.EmpresaParametros{Nome: "Lanchonete"}, false, config.PrinterMargins{}, modelo.dots, modelo.cols)
		if n := bytes.Count(buf, []byte{0x1D, 0x76, 0x30, 0x00}); n != 2 {
			t.Fatalf("largura %d: esperava 2 QR Codes em imagem, got %d", modelo.dots, n)
		}
		texto := string(buf)
		nome := strings.Index(texto, "JOAO")
		wifi := strings.Index(texto, "WI-FI")
		acesso := strings.Index(texto, "ACESSO AO SISTEMA")
		if nome < 0 || wifi < nome || acesso < wifi {
			t.Fatalf("largura %d: ordem esperada nome > wi-fi > acesso (%d, %d, %d)", modelo.dots, nome, wifi, acesso)
		}
		if !strings.Contains(texto, "Senha: senha 123") || !strings.Contains(texto, "Senha: 4821") {
			t.Fatalf("largura %d: senhas da wi-fi e do garcom deveriam sair em texto", modelo.dots)
		}
		if !bytes.HasSuffix(buf, []byte{0x1D, 0x56, 0x42, 0x00}) {
			t.Fatalf("largura %d: deveria terminar com corte", modelo.dots)
		}
	}
}

func TestBuildEscPOSAcessoGarcom_SemWifi(t *testing.T) {
	req := acessoGarcomExemplo()
	req.WifiQRCode, req.WifiNome, req.WifiSenha = "", "", ""
	buf := buildEscPOSAcessoGarcom(req, config.EmpresaParametros{}, false, config.PrinterMargins{}, 576, 48)
	if n := bytes.Count(buf, []byte{0x1D, 0x76, 0x30, 0x00}); n != 1 {
		t.Fatalf("esperava 1 QR Code, got %d", n)
	}
	if strings.Contains(string(buf), "WI-FI") {
		t.Fatalf("sem wi-fi configurada nao deveria imprimir o bloco WI-FI")
	}
}

func TestBuildQRRasterCentralizado_CabeNaBobina(t *testing.T) {
	longo := "http://192.168.0.10/login?acesso=" + strings.Repeat("A", 200)
	cmd, ok := buildQRRasterCentralizado(longo, 376, 5)
	if !ok {
		t.Fatalf("QR deveria caber em 58mm diminuindo o modulo")
	}
	larguraBytes := int(cmd[4]) + int(cmd[5])*256
	if larguraBytes != 47 {
		t.Fatalf("largura do raster = %d bytes, esperava 47", larguraBytes)
	}
}

func TestBuildFallbackAcessoGarcom_Texto(t *testing.T) {
	got := buildFallbackAcessoGarcom(acessoGarcomExemplo(), config.EmpresaParametros{}, 48)
	for _, want := range []string{"JOAO", "Rede: Lanchonete Clientes", "Senha: senha 123", "http://192.168.0.10/login", "Usuario: JOAO", "Senha: 4821"} {
		if !strings.Contains(got, want) {
			t.Fatalf("esperava %q no texto, got:\n%s", want, got)
		}
	}
}
