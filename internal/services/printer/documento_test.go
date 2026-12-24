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

var documentoHora = time.Date(2026, 12, 16, 10, 30, 0, 0, time.Local)

// Bobinas testadas: 56mm e 80mm, com as colunas que cabem em cada uma.
var documentoBobinas = []struct {
	modelo string
	dots   int
	cols   int
}{
	{"56mm", 384, conferenciaCols(384, 32)},
	{"80mm", 576, conferenciaCols(576, 48)},
}

// Igual ao que a tela manda (goopedir-local, comissao/imprimirCanhoto.js). O
// valor vem com espaço não separável, como o navegador formata.
func canhotoExemplo(segundaVia bool) models.DocumentoRequest {
	linhas := []models.DocumentoLinha{{Tipo: "titulo", Texto: "PAGAMENTO DE COMISSAO"}}
	if segundaVia {
		linhas = append(linhas, models.DocumentoLinha{Tipo: "titulo", Texto: "SEGUNDA VIA"})
	}
	linhas = append(linhas,
		models.DocumentoLinha{Tipo: "titulo", Texto: "JOÃO DA CONCEIÇÃO"},
		models.DocumentoLinha{Tipo: "subtitulo", Texto: "01/12/2026 a 15/12/2026"},
		models.DocumentoLinha{Tipo: "separador"},
		models.DocumentoLinha{Tipo: "valor", Texto: "Pagamento", Valor: "No 15"},
		models.DocumentoLinha{Tipo: "valor", Texto: "Pago em", Valor: "16/12/2026"},
		models.DocumentoLinha{Tipo: "separador"},
		models.DocumentoLinha{Tipo: "valor", Texto: "Comissao base", Valor: "R$\u00a040,00"},
		models.DocumentoLinha{Tipo: "valor", Texto: "Comissao por produto", Valor: "R$\u00a012,50"},
		models.DocumentoLinha{Tipo: "valor", Texto: "Comissao por categoria", Valor: "R$\u00a07,50"},
		models.DocumentoLinha{Tipo: "destaque", Texto: "TOTAL", Valor: "R$\u00a060,00"},
		models.DocumentoLinha{Tipo: "assinatura", Texto: "Assinatura"},
	)
	req := models.DocumentoRequest{
		ImprimirAgora: true, Driver: "CAIXA", Modelo: "80mm", Operador: "Carlos",
		UUID: "abc", Titulo: "Comissao Joao", Linhas: linhas,
	}
	req.Normalize()
	return req
}

func linhasDocumento(req models.DocumentoRequest, cols int) []string {
	texto := buildFallbackDocumento(req, config.EmpresaParametros{Nome: "Lanchonete"}, documentoHora, cols)
	return strings.Split(strings.TrimRight(texto, "\n"), "\n")
}

func indiceLinha(linhas []string, quer func(string) bool) int {
	for i, l := range linhas {
		if quer(l) {
			return i
		}
	}
	return -1
}

func TestDocumento_Canhoto(t *testing.T) {
	for _, b := range documentoBobinas {
		t.Run(b.modelo, func(t *testing.T) {
			linhas := linhasDocumento(canhotoExemplo(false), b.cols)
			for _, l := range linhas {
				if len(l) > b.cols {
					t.Errorf("linha passa de %d colunas: %q", b.cols, l)
				}
			}

			anterior := -1
			for _, quer := range []string{"Lanchonete", "PAGAMENTO DE COMISSAO", "JOAO DA CONCEICAO", "01/12/2026 a 15/12/2026"} {
				i := indiceLinha(linhas, func(l string) bool { return strings.TrimSpace(l) == quer })
				if i <= anterior {
					t.Fatalf("esperava %q depois da linha %d em:\n%s", quer, anterior, strings.Join(linhas, "\n"))
				}
				anterior = i
			}
			for _, v := range [][2]string{
				{"Pagamento", "No 15"},
				{"Pago em", "16/12/2026"},
				{"Comissao base", "R$ 40,00"},
				{"Comissao por produto", "R$ 12,50"},
				{"Comissao por categoria", "R$ 7,50"},
				{"TOTAL", "R$ 60,00"},
			} {
				i := indiceLinha(linhas, func(l string) bool {
					return strings.HasPrefix(l, v[0]+" ") && strings.HasSuffix(l, " "+v[1]) && len(l) == b.cols
				})
				if i <= anterior {
					t.Fatalf("esperava %q com %q na direita em:\n%s", v[0], v[1], strings.Join(linhas, "\n"))
				}
				anterior = i
			}

			assinatura := indiceLinha(linhas, func(l string) bool { return strings.TrimSpace(l) == "Assinatura" })
			if assinatura <= anterior+3 || linhas[assinatura-1] != strings.Repeat("_", b.cols) || linhas[assinatura-2] != "" {
				t.Fatalf("esperava espaco, traco e Assinatura depois do total em:\n%s", strings.Join(linhas, "\n"))
			}
			if strings.Contains(strings.Join(linhas, "\n"), "SEGUNDA VIA") {
				t.Fatalf("a primeira impressao nao pode sair como SEGUNDA VIA")
			}
		})
	}
}

func TestDocumento_CanhotoSegundaVia(t *testing.T) {
	for _, b := range documentoBobinas {
		buf := buildEscPOSDocumento(canhotoExemplo(true), config.EmpresaParametros{}, documentoHora, false, config.PrinterMargins{}, b.dots, b.cols)
		if n := bytes.Count(buf, []byte("SEGUNDA VIA")); n != 1 {
			t.Fatalf("%s: esperava SEGUNDA VIA uma vez, got %d", b.modelo, n)
		}
	}
}

func TestDocumento_EscPOSDestacaTotalECorta(t *testing.T) {
	for _, b := range documentoBobinas {
		buf := buildEscPOSDocumento(canhotoExemplo(false), config.EmpresaParametros{}, documentoHora, false, config.PrinterMargins{}, b.dots, b.cols)
		if !bytes.Contains(buf, append([]byte{0x1B, 0x45, 0x01, 0x1D, 0x21, 0x01}, "TOTAL"...)) {
			t.Fatalf("%s: o total deveria sair em negrito e altura dupla", b.modelo)
		}
		if !bytes.HasSuffix(buf, []byte{0x1D, 0x56, 0x42, 0x00}) || bytes.Count(buf, []byte{0x1D, 0x56, 0x42, 0x00}) != 1 {
			t.Fatalf("%s: esperava um corte, no fim", b.modelo)
		}
	}
}

func TestDocumento_ViasCabecalhoERodape(t *testing.T) {
	req := canhotoExemplo(false)
	req.Vias = []string{"1a via - Cliente", "2a via - Caixa"}
	req.SemCabecalho = true
	buf := buildEscPOSDocumento(req, config.EmpresaParametros{Nome: "Lanchonete"}, documentoHora, false, config.PrinterMargins{}, 576, 47)
	texto := string(buf)
	if n := bytes.Count(buf, []byte{0x1D, 0x56, 0x42, 0x00}); n != 2 {
		t.Fatalf("esperava um corte por via, got %d", n)
	}
	for _, quer := range []string{"1a via - Cliente", "2a via - Caixa"} {
		if strings.Count(texto, quer) != 1 {
			t.Fatalf("esperava %q uma vez", quer)
		}
	}
	if strings.Contains(texto, "Lanchonete") {
		t.Fatalf("sem_cabecalho nao deveria imprimir a empresa")
	}
	for _, quer := range []string{"Carlos", "16/12/2026 10:30"} {
		if strings.Count(texto, quer) != 2 {
			t.Fatalf("esperava %q em cada via", quer)
		}
	}
}

func TestDocumento_DemaisLinhas(t *testing.T) {
	req := models.DocumentoRequest{SemCabecalho: true, Linhas: []models.DocumentoLinha{
		{Tipo: "negrito", Texto: "ITENS"},
		{Tipo: "valor", Texto: "  2x Hamburguer artesanal com queijo e bacon", Valor: "R$ 50,00"},
		{Tipo: "texto", Texto: "    sem cebola"},
		{Tipo: "branco"},
		{Tipo: "campo", Texto: "Dinheiro"},
		{Tipo: "valor", Texto: "Cliente", Valor: "Maria Aparecida dos Santos Oliveira Ferreira de Souza"},
	}}
	req.Normalize()
	for _, b := range documentoBobinas {
		linhas := linhasDocumento(req, b.cols)
		texto := strings.Join(linhas, "\n")
		for _, l := range linhas {
			if len(l) > b.cols {
				t.Errorf("%s: linha passa de %d colunas: %q", b.modelo, b.cols, l)
			}
		}
		if indiceLinha(linhas, func(l string) bool { return strings.HasPrefix(l, "  ") && strings.HasSuffix(l, "R$ 50,00") }) < 0 {
			t.Errorf("%s: item comprido deveria quebrar e manter o valor:\n%s", b.modelo, texto)
		}
		if indiceLinha(linhas, func(l string) bool { return l == "    sem cebola" }) < 0 {
			t.Errorf("%s: deveria manter o recuo da observacao:\n%s", b.modelo, texto)
		}
		if indiceLinha(linhas, func(l string) bool { return strings.HasPrefix(l, "Dinheiro ____") && len(l) == b.cols }) < 0 {
			t.Errorf("%s: campo deveria ter um traco para preencher:\n%s", b.modelo, texto)
		}
		if junto := strings.Join(strings.Fields(texto), " "); !strings.Contains(junto, "Cliente Maria Aparecida dos Santos Oliveira Ferreira de Souza") {
			t.Errorf("%s: valor comprido nao pode ser cortado:\n%s", b.modelo, texto)
		}
	}
}

func TestDocumento_Validacao(t *testing.T) {
	if err := canhotoExemplo(false).Validate(); err != nil {
		t.Fatalf("canhoto deveria ser valido: %v", err)
	}
	for nome, muda := range map[string]func(*models.DocumentoRequest){
		"sem linhas":        func(r *models.DocumentoRequest) { r.Linhas = nil },
		"sem driver":        func(r *models.DocumentoRequest) { r.Driver = "" },
		"modelo invalido":   func(r *models.DocumentoRequest) { r.Modelo = "100mm" },
		"tipo desconhecido": func(r *models.DocumentoRequest) { r.Linhas[0].Tipo = "outro" },
	} {
		req := canhotoExemplo(false)
		muda(&req)
		if req.Validate() == nil {
			t.Errorf("%s: deveria ser recusado", nome)
		}
	}
}
