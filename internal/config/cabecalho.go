package config

import (
	"errors"
	"strings"
	"unicode/utf8"
)

// Posição da logo no cabeçalho dos cupons.
const (
	LogoPosicaoNenhuma  = "nenhuma"
	LogoPosicaoCentro   = "centro"   // logo em cima, informações embaixo
	LogoPosicaoEsquerda = "esquerda" // logo à esquerda, informações ao lado
)

// CabecalhoLayout é o desenho do cabeçalho para uma largura de bobina.
type CabecalhoLayout struct {
	LogoPosicao   string `json:"logo_posicao"`
	LogoLarguraMM int    `json:"logo_largura_mm"`

	MostrarNome      bool `json:"mostrar_nome"`
	MostrarRazao     bool `json:"mostrar_razao"`
	MostrarCNPJ      bool `json:"mostrar_cnpj"`
	MostrarIE        bool `json:"mostrar_ie"`
	MostrarEndereco  bool `json:"mostrar_endereco"`
	CNPJIEMesmaLinha bool `json:"cnpj_ie_mesma_linha"`

	// Linhas livres (telefone, Instagram...), uma por linha.
	TextoExtra string `json:"texto_extra"`

	NomeTamanho  string `json:"nome_tamanho"`  // normal|grande|muito_grande
	NomeNegrito  bool   `json:"nome_negrito"`  //
	TextoTamanho string `json:"texto_tamanho"` // pequeno|normal|grande
	Alinhamento  string `json:"alinhamento"`   // centro|esquerda (texto com logo no centro ou sem logo)
}

// CabecalhoConfig guarda o layout do cabeçalho dos cupons. Sem Ativo, os cupons
// saem com o cabeçalho de texto antigo.
type CabecalhoConfig struct {
	Ativo bool `json:"ativo"`
	// PNG da logo em base64 (já reduzido na gravação).
	LogoBase64 string `json:"logo_base64,omitempty"`
	// Ponto de corte do preto e branco da logo (1 a 254). Mais alto = mais preto.
	LogoLimiar int `json:"logo_limiar"`

	Largura58 CabecalhoLayout `json:"largura_58"`
	Largura80 CabecalhoLayout `json:"largura_80"`
}

// Layout devolve o desenho da largura pedida: bobina estreita (56/58 mm) ou 80 mm.
func (c CabecalhoConfig) Layout(estreita bool) CabecalhoLayout {
	if estreita {
		return c.Largura58
	}
	return c.Largura80
}

func defaultCabecalhoLayout(estreita bool) CabecalhoLayout {
	l := CabecalhoLayout{
		LogoPosicao:     LogoPosicaoCentro,
		LogoLarguraMM:   40,
		MostrarNome:     true,
		MostrarRazao:    true,
		MostrarCNPJ:     true,
		MostrarIE:       true,
		MostrarEndereco: true,
		NomeTamanho:     "grande",
		NomeNegrito:     true,
		TextoTamanho:    "normal",
		Alinhamento:     "centro",
	}
	if estreita {
		l.LogoLarguraMM = 28
		l.NomeTamanho = "normal"
		l.TextoTamanho = "pequeno"
	}
	return l
}

func DefaultCabecalhoConfig() CabecalhoConfig {
	return CabecalhoConfig{
		LogoLimiar: 160,
		Largura58:  defaultCabecalhoLayout(true),
		Largura80:  defaultCabecalhoLayout(false),
	}
}

func normalizeCabecalhoLayout(l CabecalhoLayout, estreita bool) CabecalhoLayout {
	def := defaultCabecalhoLayout(estreita)
	if l == (CabecalhoLayout{}) {
		return def
	}
	l.LogoPosicao = strings.ToLower(strings.TrimSpace(l.LogoPosicao))
	switch l.LogoPosicao {
	case LogoPosicaoNenhuma, LogoPosicaoCentro, LogoPosicaoEsquerda:
	default:
		l.LogoPosicao = def.LogoPosicao
	}
	if l.LogoLarguraMM <= 0 {
		l.LogoLarguraMM = def.LogoLarguraMM
	}
	switch l.NomeTamanho {
	case "normal", "grande", "muito_grande":
	default:
		l.NomeTamanho = def.NomeTamanho
	}
	switch l.TextoTamanho {
	case "pequeno", "normal", "grande":
	default:
		l.TextoTamanho = def.TextoTamanho
	}
	switch l.Alinhamento {
	case "centro", "esquerda":
	default:
		l.Alinhamento = def.Alinhamento
	}
	l.TextoExtra = strings.TrimSpace(strings.ReplaceAll(strings.ReplaceAll(l.TextoExtra, "\r\n", "\n"), "\r", "\n"))
	return l
}

// NormalizeCabecalhoConfig preenche o que faltar com o padrão.
func NormalizeCabecalhoConfig(c CabecalhoConfig) CabecalhoConfig {
	c.LogoBase64 = strings.TrimSpace(c.LogoBase64)
	if i := strings.Index(c.LogoBase64, ","); i >= 0 && strings.HasPrefix(c.LogoBase64, "data:") {
		c.LogoBase64 = c.LogoBase64[i+1:]
	}
	if c.LogoLimiar <= 0 || c.LogoLimiar >= 255 {
		c.LogoLimiar = 160
	}
	c.Largura58 = normalizeCabecalhoLayout(c.Largura58, true)
	c.Largura80 = normalizeCabecalhoLayout(c.Largura80, false)
	return c
}

func validateCabecalhoLayout(l CabecalhoLayout, nome string, maxMM int) error {
	if l.LogoLarguraMM < 5 || l.LogoLarguraMM > maxMM {
		return errors.New("largura da logo inválida na bobina de " + nome)
	}
	if utf8.RuneCountInString(l.TextoExtra) > 200 {
		return errors.New("texto extra muito grande na bobina de " + nome + " (até 200 caracteres)")
	}
	if strings.Count(l.TextoExtra, "\n") > 3 {
		return errors.New("texto extra com linhas demais na bobina de " + nome + " (até 4 linhas)")
	}
	return nil
}

func ValidateCabecalhoConfig(c CabecalhoConfig) error {
	c = NormalizeCabecalhoConfig(c)
	if err := validateCabecalhoLayout(c.Largura58, "58 mm", 47); err != nil {
		return err
	}
	if err := validateCabecalhoLayout(c.Largura80, "80 mm", 71); err != nil {
		return err
	}
	// ~1,5 MB de base64: a tela já manda a logo reduzida
	if len(c.LogoBase64) > 1_500_000 {
		return errors.New("logo muito grande")
	}
	return nil
}

func (m *Manager) GetCabecalhoConfig() CabecalhoConfig {
	m.mu.RLock()
	c := m.cabecalho
	m.mu.RUnlock()
	return NormalizeCabecalhoConfig(c)
}

func (m *Manager) SetCabecalhoConfig(c CabecalhoConfig) error {
	c = NormalizeCabecalhoConfig(c)
	if err := ValidateCabecalhoConfig(c); err != nil {
		return err
	}
	m.mu.Lock()
	m.cabecalho = c
	m.mu.Unlock()
	return m.save()
}
