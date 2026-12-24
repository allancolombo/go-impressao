package models

import (
	"fmt"
	"strings"
)

// Tipos de linha aceitos pelo POST /impressao/documento.
const (
	DocLinhaTitulo     = "titulo"     // centralizada e em negrito
	DocLinhaSubtitulo  = "subtitulo"  // centralizada
	DocLinhaTexto      = "texto"      // à esquerda, quebra em várias linhas
	DocLinhaNegrito    = "negrito"    // texto em negrito
	DocLinhaValor      = "valor"      // texto à esquerda, valor à direita
	DocLinhaDestaque   = "destaque"   // valor em negrito
	DocLinhaCampo      = "campo"      // texto e um traço para preencher à mão
	DocLinhaSeparador  = "separador"  // linha de traços
	DocLinhaBranco     = "branco"     // linha vazia
	DocLinhaAssinatura = "assinatura" // traço e o texto embaixo
)

// MaxDocumentoLinhas limita o tamanho do documento avulso.
const MaxDocumentoLinhas = 400

type DocumentoLinha struct {
	Tipo  string `json:"tipo"`
	Texto string `json:"texto"`
	Valor string `json:"valor,omitempty"`
}

// DocumentoRequest é um cupom avulso montado pela tela (colinha do fechamento,
// recibo do fiado...). Sai na impressora de cupom com o cabeçalho da empresa.
// Cada item de Vias imprime o documento inteiro de novo, com o nome da via no
// fim e corte entre elas.
type DocumentoRequest struct {
	ImprimirAgora bool             `json:"imprimir_agora"`
	Driver        string           `json:"driver"`
	Modelo        string           `json:"modelo"` // "56mm" | "58mm" | "80mm"
	Operador      string           `json:"operador,omitempty"`
	Titulo        string           `json:"titulo"`
	SemCabecalho  bool             `json:"sem_cabecalho,omitempty"`
	Linhas        []DocumentoLinha `json:"linhas"`
	Vias          []string         `json:"vias,omitempty"`
	// UUID identifica o envio: reenvio do mesmo corpo não imprime de novo.
	UUID string `json:"uuid,omitempty"`
}

func (r *DocumentoRequest) Normalize() {
	r.Driver = strings.TrimSpace(r.Driver)
	r.Modelo = strings.TrimSpace(strings.ToLower(r.Modelo))
	r.Operador = strings.TrimSpace(r.Operador)
	r.Titulo = strings.TrimSpace(r.Titulo)
	r.UUID = strings.TrimSpace(r.UUID)
	for i := range r.Linhas {
		l := &r.Linhas[i]
		l.Tipo = strings.TrimSpace(strings.ToLower(l.Tipo))
		if l.Tipo == "" {
			l.Tipo = DocLinhaTexto
		}
		// O espaço do começo é o recuo dos itens: só limpa o fim.
		l.Texto = strings.TrimRight(espacoComum(l.Texto), " \t\r\n")
		l.Valor = strings.TrimSpace(espacoComum(l.Valor))
	}
	vias := r.Vias[:0]
	for _, v := range r.Vias {
		if v = strings.TrimSpace(v); v != "" {
			vias = append(vias, v)
		}
	}
	r.Vias = vias
}

// espacoComum troca o espaço não separável do navegador ("R$ 60,00"), que a
// limpeza do texto apagaria.
func espacoComum(s string) string {
	return strings.NewReplacer("\u00a0", " ", "\u202f", " ").Replace(s)
}

func (r DocumentoRequest) Validate() error {
	var errs []string
	if r.Titulo == "" {
		errs = append(errs, `campo "titulo" é obrigatório`)
	}
	if len(r.Linhas) == 0 {
		errs = append(errs, `campo "linhas" deve ter ao menos 1 linha`)
	}
	if len(r.Linhas) > MaxDocumentoLinhas {
		errs = append(errs, fmt.Sprintf("no máximo %d linhas por documento", MaxDocumentoLinhas))
	}
	if len(r.Vias) > 5 {
		errs = append(errs, "no máximo 5 vias")
	}
	for i, l := range r.Linhas {
		switch l.Tipo {
		case DocLinhaTitulo, DocLinhaSubtitulo, DocLinhaTexto, DocLinhaNegrito,
			DocLinhaValor, DocLinhaDestaque, DocLinhaCampo, DocLinhaSeparador,
			DocLinhaBranco, DocLinhaAssinatura:
		default:
			errs = append(errs, fmt.Sprintf(`linhas[%d]: tipo %q desconhecido`, i, l.Tipo))
		}
	}
	if len(errs) > 0 {
		return fmt.Errorf("%s", strings.Join(errs, "; "))
	}
	return nil
}
