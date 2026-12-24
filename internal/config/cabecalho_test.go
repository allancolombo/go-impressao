package config

import (
	"io"
	"log"
	"path/filepath"
	"testing"
)

func TestCabecalhoConfigSalvaECarrega(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	m := &Manager{logger: log.New(io.Discard, "", 0), path: path}

	if c := m.GetCabecalhoConfig(); c.Ativo || !c.Largura80.MostrarCNPJ || c.Largura58.LogoLarguraMM != 28 {
		t.Fatalf("padrão inesperado: %+v", c)
	}

	c := DefaultCabecalhoConfig()
	c.Ativo = true
	c.LogoBase64 = "iVBORw0KGgo="
	c.Largura58.LogoPosicao = LogoPosicaoEsquerda
	c.Largura58.MostrarRazao = false
	c.Largura80.TextoExtra = "Tel 1\r\nTel 2"
	if err := m.SetCabecalhoConfig(c); err != nil {
		t.Fatal(err)
	}

	m2 := &Manager{logger: log.New(io.Discard, "", 0), path: path}
	if err := m2.load(); err != nil {
		t.Fatal(err)
	}
	got := m2.GetCabecalhoConfig()
	if !got.Ativo || got.LogoBase64 != c.LogoBase64 || got.Largura58.LogoPosicao != LogoPosicaoEsquerda || got.Largura58.MostrarRazao || got.Largura80.TextoExtra != "Tel 1\nTel 2" {
		t.Fatalf("config recarregada diferente: %+v", got)
	}

	// Os dados da empresa levam o layout junto para a impressão
	m2.empresa = EmpresaParametros{Nome: "Loja"}
	m2.hasEmpresa = true
	if e, _ := m2.GetEmpresaParametros(); !e.Cabecalho.Ativo {
		t.Fatal("GetEmpresaParametros deveria trazer o layout do cabeçalho")
	}
}

func TestCabecalhoConfigValida(t *testing.T) {
	c := DefaultCabecalhoConfig()
	c.Largura58.LogoLarguraMM = 60
	if err := ValidateCabecalhoConfig(c); err == nil {
		t.Fatal("logo de 60 mm não cabe na bobina de 58")
	}
	c = DefaultCabecalhoConfig()
	c.Largura80.TextoExtra = "1\n2\n3\n4\n5"
	if err := ValidateCabecalhoConfig(c); err == nil {
		t.Fatal("mais de 4 linhas extras deveria falhar")
	}
}
