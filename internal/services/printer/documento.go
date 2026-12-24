//go:build windows

package printer

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/goopedir/go-impressao/internal/config"
	"github.com/goopedir/go-impressao/internal/models"
)

// Menor espaço que ainda vale a pena para escrever ao lado de um texto.
const documentoEspacoMinimo = 10

// PrintDocumento imprime um cupom avulso montado pela tela, uma vez por via.
func (p *WindowsPrinter) PrintDocumento(ctx context.Context, req models.DocumentoRequest) error {
	printerName, err := p.resolvePrinterName(ctx, req.Driver)
	if err != nil {
		return err
	}
	req.Driver = printerName

	_, workOffline, err := p.getPrinterInfo(ctx, printerName)
	if err != nil {
		return err
	}
	if workOffline {
		return fmt.Errorf("a impressora %q está indisponível/offline", printerName)
	}

	maxWidthDots := 576
	maxCols := 48
	if isNarrowModelo(req.Modelo) {
		maxWidthDots = 384
		maxCols = 32
	}

	var margins config.PrinterMargins
	hasMargins := false
	var empresaCfg config.EmpresaParametros
	if p.cfg != nil {
		if pc, ok := p.cfg.GetPrinterConfig(printerName); ok {
			margins = pc.Margens
			hasMargins = true
		}
		// Sem os dados da empresa o documento sai do mesmo jeito, sem cabeçalho.
		var ok bool
		if empresaCfg, ok = p.cfg.GetEmpresaParametros(); !ok && !req.SemCabecalho {
			_, _ = p.cfg.RefreshEmpresaParametros(ctx)
			empresaCfg, _ = p.cfg.GetEmpresaParametros()
		}
	}

	// As colunas configuradas valem para a fonte da conferência, que pode ser
	// menor. Aqui a fonte é a normal: não passa do que cabe na bobina.
	cols := minInt(
		p.conferenciaConfiguredCols(printerName, req.Modelo, maxWidthDots, maxCols),
		conferenciaCols(maxWidthDots, maxCols),
	)
	printedAt := time.Now()
	payload := buildEscPOSDocumento(req, empresaCfg, printedAt, hasMargins, margins, maxWidthDots, cols)
	if err := ctx.Err(); err != nil {
		return err
	}

	p.logger.Printf("impressão: documento impressora_windows=%q modelo=%q uuid=%q vias=%d modo=raw_escpos bytes=%d", printerName, req.Modelo, req.UUID, len(documentoVias(req)), len(payload))
	if err := printRAW(printerName, payload); err == nil {
		return nil
	}

	tmp, err := os.CreateTemp("", "documento-*.txt")
	if err != nil {
		return fmt.Errorf("erro ao criar arquivo temporário: %w", err)
	}
	tmpPath := tmp.Name()
	_ = tmp.Close()
	defer func() { _ = os.Remove(tmpPath) }()

	if err := os.WriteFile(tmpPath, []byte(buildFallbackDocumento(req, empresaCfg, printedAt, cols)), 0o600); err != nil {
		return fmt.Errorf("erro ao gravar arquivo temporário: %w", err)
	}
	script := fmt.Sprintf(
		"Get-Content -LiteralPath '%s' -Raw -Encoding UTF8 | Out-Printer -Name '%s'",
		escapePSSingleQuoted(tmpPath),
		escapePSSingleQuoted(printerName),
	)
	p.logger.Printf("impressão: documento fallback Out-Printer impressora_windows=%q", printerName)
	if _, err := runPowerShell(ctx, script); err != nil {
		return fmt.Errorf("falha ao enviar para impressão: %w", err)
	}
	return nil
}

// documentoSaida é uma linha pronta, já com recuo e alinhamento.
type documentoSaida struct {
	texto   string
	negrito bool
	alto    bool // altura dupla: ocupa as mesmas colunas
}

// documentoVias devolve ao menos uma via (sem nome).
func documentoVias(req models.DocumentoRequest) []string {
	if len(req.Vias) == 0 {
		return []string{""}
	}
	return req.Vias
}

// documentoTexto limpa o texto. O valor em reais chega da tela com espaço não
// separável ("R$ 60,00"), que a limpeza apagaria.
func documentoTexto(s string) string {
	s = strings.NewReplacer("\u00a0", " ", "\u202f", " ").Replace(s)
	return sanitizeOneLineASCII(s)
}

func documentoRecuo(s string, cols int) string {
	recuo := len(s) - len(strings.TrimLeft(s, " "))
	return strings.Repeat(" ", minInt(recuo, cols/4))
}

func documentoParagrafo(s string, cols int) []string {
	recuo := documentoRecuo(s, cols)
	linhas := wrapTextASCII(documentoTexto(s), cols-len(recuo))
	for i := range linhas {
		linhas[i] = recuo + linhas[i]
	}
	return linhas
}

func documentoCentro(s string, cols int) []string {
	linhas := wrapTextASCII(documentoTexto(s), cols)
	for i := range linhas {
		linhas[i] = strings.TrimRight(centerASCII(linhas[i], cols), " ")
	}
	return linhas
}

// documentoTextoValor põe o valor à direita. Texto comprido quebra e o valor
// fica na última linha; valor comprido desce para as linhas de baixo.
func documentoTextoValor(texto, valor string, cols int) []string {
	valor = documentoTexto(valor)
	if valor == "" {
		return documentoParagrafo(texto, cols)
	}
	recuo := documentoRecuo(texto, cols)
	largura := cols - len(recuo) - len(valor) - 1
	limpo := documentoTexto(texto)
	if limpo != "" && len(limpo) > largura && largura < documentoEspacoMinimo {
		linhas := documentoParagrafo(texto, cols)
		for _, l := range wrapTextASCII(valor, cols) {
			linhas = append(linhas, padLeftASCII(l, cols))
		}
		return linhas
	}
	if limpo == "" {
		var linhas []string
		for _, l := range wrapTextASCII(valor, cols) {
			linhas = append(linhas, padLeftASCII(l, cols))
		}
		return linhas
	}
	linhas := wrapTextASCII(limpo, largura)
	for i := range linhas {
		linhas[i] = recuo + linhas[i]
	}
	ultima := len(linhas) - 1
	linhas[ultima] += padLeftASCII(valor, cols-len(linhas[ultima]))
	return linhas
}

// documentoCampo deixa um traço ao lado do texto para preencher à mão.
func documentoCampo(texto string, cols int) []string {
	linhas := documentoParagrafo(texto, cols)
	if len(linhas) == 0 {
		return []string{strings.Repeat("_", cols)}
	}
	ultima := len(linhas) - 1
	if espaco := cols - len(linhas[ultima]) - 1; espaco >= documentoEspacoMinimo {
		linhas[ultima] += " " + strings.Repeat("_", espaco)
		return linhas
	}
	return append(linhas, strings.Repeat("_", cols))
}

func montaDocumentoVia(req models.DocumentoRequest, empresaCfg config.EmpresaParametros, printedAt time.Time, via string, cols int) []documentoSaida {
	var saida []documentoSaida
	add := func(negrito, alto bool, linhas ...string) {
		for _, l := range linhas {
			saida = append(saida, documentoSaida{texto: l, negrito: negrito, alto: alto})
		}
	}
	traco := strings.Repeat("-", cols)

	if !req.SemCabecalho {
		if cabecalho := empresaHeaderLines(empresaCfg); len(cabecalho) > 0 {
			for i, l := range cabecalho {
				add(i == 0, false, documentoCentro(l, cols)...)
			}
			add(false, false, traco)
		}
	}

	for _, l := range req.Linhas {
		switch l.Tipo {
		case models.DocumentoTitulo:
			add(true, true, documentoCentro(l.Texto, cols)...)
		case models.DocumentoSubtitulo:
			add(false, false, documentoCentro(l.Texto, cols)...)
		case models.DocumentoNegrito:
			add(true, false, documentoParagrafo(l.Texto, cols)...)
		case models.DocumentoValor:
			add(false, false, documentoTextoValor(l.Texto, l.Valor, cols)...)
		case models.DocumentoDestaque:
			add(true, true, documentoTextoValor(l.Texto, l.Valor, cols)...)
		case models.DocumentoCampo:
			// A linha em branco dá altura para a letra de quem preenche.
			add(false, false, documentoCampo(l.Texto, cols)...)
			add(false, false, "")
		case models.DocumentoSeparador:
			add(false, false, traco)
		case models.DocumentoBranco:
			add(false, false, "")
		case models.DocumentoAssinatura:
			add(false, false, "", "", "", strings.Repeat("_", cols))
			add(false, false, documentoCentro(l.Texto, cols)...)
		default:
			add(false, false, documentoParagrafo(l.Texto, cols)...)
		}
	}

	add(false, false, "")
	if via != "" {
		add(true, false, documentoCentro(via, cols)...)
	}
	if req.Operador != "" {
		add(false, false, documentoTextoValor("Operador", req.Operador, cols)...)
	}
	add(false, false, documentoTextoValor("Impresso em", printedAt.Format("02/01/2006 15:04"), cols)...)
	return saida
}

func buildEscPOSDocumento(req models.DocumentoRequest, empresaCfg config.EmpresaParametros, printedAt time.Time, hasMargins bool, margins config.PrinterMargins, maxWidthDots int, cols int) []byte {
	leftDots := 8
	widthDots := maxWidthDots - leftDots
	topLines, bottomLines := 0, 0
	if hasMargins {
		topLines = mmToLines(margins.TopoMM)
		bottomLines = mmToLines(margins.BaseMM)
	}

	buf := make([]byte, 0, 2048)
	buf = append(buf, 0x1B, 0x40)       // init
	buf = append(buf, 0x1B, 0x4D, 0x00) // fonte normal
	buf = append(buf, 0x1B, 0x32)       // espaçamento padrão
	buf = append(buf, 0x1B, 0x74, 0x02) // CP850
	buf = append(buf, 0x1D, 0x4C, byte(leftDots%256), byte(leftDots/256))
	buf = append(buf, 0x1D, 0x57, byte(widthDots%256), byte(widthDots/256))
	buf = append(buf, 0x1B, 0x61, 0x00) // esquerda: o texto já vem alinhado

	for _, via := range documentoVias(req) {
		if topLines > 0 {
			buf = append(buf, 0x1B, 0x64, byte(minInt(topLines, 255)))
		}
		for _, l := range montaDocumentoVia(req, empresaCfg, printedAt, via, cols) {
			if l.negrito {
				buf = append(buf, 0x1B, 0x45, 0x01)
			}
			if l.alto {
				buf = append(buf, 0x1D, 0x21, 0x01)
			}
			buf = append(buf, encodeCP850(l.texto)...)
			buf = append(buf, '\n')
			if l.alto {
				buf = append(buf, 0x1D, 0x21, 0x00)
			}
			if l.negrito {
				buf = append(buf, 0x1B, 0x45, 0x00)
			}
		}
		if bottomLines > 0 {
			buf = append(buf, 0x1B, 0x64, byte(minInt(bottomLines, 255)))
		}
		buf = append(buf, 0x1D, 0x56, 0x42, 0x00) // corte
	}
	return buf
}

// buildFallbackDocumento é a versão em texto puro. Cada via sai numa página.
func buildFallbackDocumento(req models.DocumentoRequest, empresaCfg config.EmpresaParametros, printedAt time.Time, cols int) string {
	var b strings.Builder
	for i, via := range documentoVias(req) {
		if i > 0 {
			b.WriteString("\f")
		}
		for _, l := range montaDocumentoVia(req, empresaCfg, printedAt, via, cols) {
			b.WriteString(l.texto)
			b.WriteString("\n")
		}
	}
	return b.String()
}
