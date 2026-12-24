package models

import (
	"errors"
	"fmt"
	"strings"
)

// Tipos de linha do documento avulso, os mesmos que as telas mandam
// (goopedir-local, src/controller/impressaoDocumento.js).
const (
	DocumentoTitulo     = "titulo"
	DocumentoSubtitulo  = "subtitulo"
	DocumentoTexto      = "texto"
	DocumentoNegrito    = "negrito"
	DocumentoValor      = "valor"    // texto à esquerda, valor à direita
	DocumentoDestaque   = "destaque" // como valor, em negrito e maior
	DocumentoCampo      = "campo"    // texto e um traço para preencher à mão
	DocumentoSeparador  = "separador"
	DocumentoBranco     = "branco"
	DocumentoAssinatura = "assinatura" // espaço, traço e o texto embaixo
)

const documentoMaxVias = 10

// DocumentoLinha é uma linha montada pela tela.
type DocumentoLinha struct {
	Tipo  string `json:"tipo"`
	Texto string `json:"texto,omitempty"`
	Valor string `json:"valor,omitempty"`
}

// DocumentoRequest imprime um cupom avulso montado pela tela (canhoto da
// comissão, colinha do caixa, recibo e consumo do fiado).
type DocumentoRequest struct {
	ImprimirAgora bool   `json:"imprimir_agora"`
	Driver        string `json:"driver"`
	Modelo        string `json:"modelo"` // "56mm" | "58mm" | "80mm"
	Operador      string `json:"operador,omitempty"`
	UUID          string `json:"uuid,omitempty"` // o mesmo uuid é o mesmo pedido de impressão

	Titulo       string           `json:"titulo,omitempty"` // identifica o documento no histórico; não é impresso
	Linhas       []DocumentoLinha `json:"linhas"`
	Vias         []string         `json:"vias,omitempty"` // nome de cada via; vazio = uma via sem nome
	SemCabecalho bool             `json:"sem_cabecalho,omitempty"`
}

func (r *DocumentoRequest) Normalize() {
	r.Driver = strings.TrimSpace(r.Driver)
	r.Modelo = strings.TrimSpace(strings.ToLower(r.Modelo))
	r.Operador = strings.TrimSpace(r.Operador)
	r.UUID = strings.TrimSpace(r.UUID)
	r.Titulo = strings.TrimSpace(r.Titulo)
	for i := range r.Linhas {
		l := &r.Linhas[i]
		l.Tipo = strings.TrimSpace(strings.ToLower(l.Tipo))
		if l.Tipo == "" {
			l.Tipo = DocumentoTexto
		}
		// O espaço do começo é o recuo dos itens: só limpa o fim.
		l.Texto = strings.TrimRight(l.Texto, " \t\r\n")
		l.Valor = strings.TrimSpace(l.Valor)
	}
	for i := range r.Vias {
		r.Vias[i] = strings.TrimSpace(r.Vias[i])
	}
}

func (r DocumentoRequest) Validate() error {
	var errs []string
	if len(r.Linhas) == 0 {
		errs = append(errs, `campo "linhas" é obrigatório`)
	}
	for i, l := range r.Linhas {
		if !documentoTipoValido(l.Tipo) {
			errs = append(errs, fmt.Sprintf(`linha %d: tipo %q desconhecido`, i+1, l.Tipo))
		}
	}
	if len(r.Vias) > documentoMaxVias {
		errs = append(errs, fmt.Sprintf(`campo "vias" aceita no máximo %d vias`, documentoMaxVias))
	}
	if r.Driver == "" {
		errs = append(errs, `campo "driver" é obrigatório`)
	}
	if r.Modelo == "" {
		errs = append(errs, `campo "modelo" é obrigatório`)
	} else if r.Modelo != "56mm" && r.Modelo != "58mm" && r.Modelo != "80mm" {
		errs = append(errs, `campo "modelo" deve ser "56mm", "58mm" ou "80mm"`)
	}
	if len(errs) > 0 {
		return errors.New(strings.Join(errs, "; "))
	}
	return nil
}

func documentoTipoValido(tipo string) bool {
	switch tipo {
	case DocumentoTitulo, DocumentoSubtitulo, DocumentoTexto, DocumentoNegrito,
		DocumentoValor, DocumentoDestaque, DocumentoCampo, DocumentoSeparador,
		DocumentoBranco, DocumentoAssinatura:
		return true
	}
	return false
}
