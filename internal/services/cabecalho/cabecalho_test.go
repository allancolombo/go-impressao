package cabecalho

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/color"
	"image/png"
	"strings"
	"testing"

	"github.com/goopedir/go-impressao/internal/config"
)

func empresaTeste() config.EmpresaParametros {
	return config.EmpresaParametros{
		Nome: "Lanchonete Triângulo", Razao: "Triangulo Lanches Ltda", CNPJ: "12.345.678/0001-90",
		IE: "123.456.789", Rua: "Rua A, 10", Bairro: "Centro", Cidade: "Uberlândia", Estado: "MG", CEP: "38400-000",
	}
}

// logoQuadrada é um quadrado preto de 100x100.
func logoQuadrada(t *testing.T) string {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, 100, 100))
	for y := 0; y < 100; y++ {
		for x := 0; x < 100; x++ {
			img.Set(x, y, color.NRGBA{0, 0, 0, 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return base64.StdEncoding.EncodeToString(buf.Bytes())
}

func textos(ls []Linha) string {
	var s []string
	for _, l := range ls {
		s = append(s, l.Texto)
	}
	return strings.Join(s, "|")
}

func TestLinhasRespeitaCamposEscolhidos(t *testing.T) {
	l := config.CabecalhoLayout{MostrarNome: true, MostrarCNPJ: true, MostrarIE: true, CNPJIEMesmaLinha: true, TextoExtra: "(34) 99999-0000\n@triangulo"}
	got := textos(Linhas(empresaTeste(), l))
	want := "Lanchonete Triângulo|CNPJ: 12.345.678/0001-90 - IE: 123.456.789|(34) 99999-0000|@triangulo"
	if got != want {
		t.Fatalf("linhas\n got %q\nwant %q", got, want)
	}

	l = config.CabecalhoLayout{MostrarRazao: true, MostrarEndereco: true}
	got = textos(Linhas(empresaTeste(), l))
	if got != "Triangulo Lanches Ltda|Rua A, 10, Centro, Uberlândia/MG - CEP 38400-000" {
		t.Fatalf("só razão e endereço: %q", got)
	}
	if ls := Linhas(empresaTeste(), l); !ls[0].Nome {
		t.Fatal("razão sem o nome fantasia deveria usar a fonte do nome")
	}
}

func TestRenderLarguraDasBobinas(t *testing.T) {
	c := config.DefaultCabecalhoConfig()
	c.Ativo = true
	for _, estreita := range []bool{false, true} {
		w := LarguraDots(estreita)
		img, err := Render(empresaTeste(), c, w)
		if err != nil || img == nil {
			t.Fatalf("render (estreita=%v): %v", estreita, err)
		}
		if img.Bounds().Dx() != w {
			t.Fatalf("largura %d, esperava %d", img.Bounds().Dx(), w)
		}
		for _, v := range img.Pix {
			if v != 0 && v != 255 {
				t.Fatal("preview precisa ser só preto e branco, como a térmica")
			}
		}
	}
}

func pretoNaFaixa(img *image.Gray, x0, x1 int) int {
	n := 0
	for y := 0; y < img.Bounds().Dy(); y++ {
		for x := x0; x < x1; x++ {
			if img.GrayAt(x, y).Y == 0 {
				n++
			}
		}
	}
	return n
}

func TestRenderLogoEsquerdaTextoAoLado(t *testing.T) {
	c := config.DefaultCabecalhoConfig()
	c.LogoBase64 = logoQuadrada(t)
	c.Largura80.LogoPosicao = config.LogoPosicaoEsquerda
	c.Largura80.LogoLarguraMM = 20 // 160 dots
	img, err := Render(empresaTeste(), c, LarguraDots80)
	if err != nil {
		t.Fatal(err)
	}
	// Logo quadrada de 160 dots: o cabeçalho não passa muito disso (texto ao lado)
	if h := img.Bounds().Dy(); h < 160 || h > 200 {
		t.Fatalf("altura %d: o texto deveria ficar ao lado da logo", h)
	}
	if pretoNaFaixa(img, 0, 150) < 150*150 {
		t.Fatal("logo deveria ocupar o canto esquerdo")
	}
	if pretoNaFaixa(img, 180, LarguraDots80) == 0 {
		t.Fatal("texto deveria sair à direita da logo")
	}
}

func TestRenderLogoCentroTextoEmbaixo(t *testing.T) {
	c := config.DefaultCabecalhoConfig()
	c.LogoBase64 = logoQuadrada(t)
	c.Largura80.LogoLarguraMM = 20
	img, err := Render(empresaTeste(), c, LarguraDots80)
	if err != nil {
		t.Fatal(err)
	}
	if img.Bounds().Dy() <= 160+40 {
		t.Fatalf("altura %d: as informações deveriam vir embaixo da logo", img.Bounds().Dy())
	}
	meio := LarguraDots80 / 2
	if img.GrayAt(meio, 80).Y != 0 || img.GrayAt(10, 80).Y != 255 {
		t.Fatal("logo deveria estar centralizada")
	}
}

func TestRenderSemNadaDevolveNil(t *testing.T) {
	c := config.DefaultCabecalhoConfig()
	c.Largura80 = config.CabecalhoLayout{LogoPosicao: config.LogoPosicaoNenhuma, LogoLarguraMM: 30, Alinhamento: "centro"}
	img, err := Render(empresaTeste(), c, LarguraDots80)
	if err != nil || img != nil {
		t.Fatalf("esperava cabeçalho vazio, veio img=%v err=%v", img != nil, err)
	}
}

func TestEscPOSRaster(t *testing.T) {
	img := image.NewGray(image.Rect(0, 0, 10, 2))
	for i := range img.Pix {
		img.Pix[i] = 255
	}
	img.SetGray(0, 0, color.Gray{0})
	img.SetGray(9, 1, color.Gray{0})
	got := EscPOS(img)
	want := []byte{0x1B, 0x61, 0x00, 0x1D, 0x76, 0x30, 0x00, 2, 0, 2, 0, 0x80, 0x00, 0x00, 0x40}
	if !bytes.Equal(got, want) {
		t.Fatalf("raster\n got % x\nwant % x", got, want)
	}
}

func TestNormalizarLogoReduz(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 1200, 600))
	var buf bytes.Buffer
	_ = png.Encode(&buf, img)
	out, err := NormalizarLogo("data:image/png;base64," + base64.StdEncoding.EncodeToString(buf.Bytes()))
	if err != nil {
		t.Fatal(err)
	}
	dec, err := DecodificarLogo(out)
	if err != nil {
		t.Fatal(err)
	}
	if b := dec.Bounds(); b.Dx() != 576 || b.Dy() != 288 {
		t.Fatalf("logo reduzida para %v", b)
	}
}
