//go:build windows

package printer

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/goopedir/go-impressao/internal/config"
	"github.com/goopedir/go-impressao/internal/models"
)

// docLinhaImpressa é uma linha já cortada na largura do papel.
type docLinhaImpressa struct {
	texto   string
	centro  bool
	negrito bool
	alto    bool // altura dupla: ocupa as mesmas colunas
	// Linha de texto do cabeçalho da empresa: no ESC/POS dá lugar à imagem do
	// layout configurado (marcador cabecalho), no texto puro sai normal.
	doCabecalho bool
	// Marca onde entra a imagem do cabeçalho configurado (só no ESC/POS).
	cabecalho *config.EmpresaParametros
}

// documentoCols segue a mesma conta da sangria, para os cupons avulsos saírem
// com a mesma margem.
func documentoCols(maxWidthDots int, maxCols int) int {
	const dotsPerCol = 12
	cols := (maxWidthDots - 8) / dotsPerCol
	if cols > maxCols {
		cols = maxCols
	}
	cols -= 6
	if cols < 20 {
		cols = 20
	}
	return cols
}

// documentoRecuo é o espaço do começo da linha, como nos itens do fiado.
func documentoRecuo(s string, cols int) string {
	return strings.Repeat(" ", minInt(len(s)-len(strings.TrimLeft(s, " ")), cols/4))
}

// montarLinhasDocumento devolve uma lista de linhas por via.
func montarLinhasDocumento(req models.DocumentoRequest, empresaCfg config.EmpresaParametros, printedAt time.Time, cols int) [][]docLinhaImpressa {
	corpo := make([]docLinhaImpressa, 0, len(req.Linhas)*2+12)
	add := func(texto string, centro, negrito bool) {
		corpo = append(corpo, docLinhaImpressa{texto: texto, centro: centro, negrito: negrito})
	}
	addWrap := func(texto string, centro, negrito bool) {
		recuo := ""
		if !centro {
			recuo = documentoRecuo(texto, cols)
		}
		partes := wrapTextASCII(sanitizeTextASCII(texto), cols-len(recuo))
		if len(partes) == 0 {
			add("", false, false)
			return
		}
		for _, l := range partes {
			add(recuo+l, centro, negrito)
		}
	}

	if !req.SemCabecalho {
		if empresaCfg.Cabecalho.Ativo {
			e := empresaCfg
			corpo = append(corpo, docLinhaImpressa{cabecalho: &e})
		}
		for i, line := range empresaHeaderLines(empresaCfg) {
			n := len(corpo)
			addWrap(line, true, i == 0)
			if empresaCfg.Cabecalho.Ativo {
				for j := n; j < len(corpo); j++ {
					corpo[j].doCabecalho = true
				}
			}
		}
		add("", false, false)
	}

	for _, l := range req.Linhas {
		texto := sanitizeOneLineASCII(l.Texto)
		valor := sanitizeOneLineASCII(l.Valor)
		switch l.Tipo {
		case models.DocLinhaTitulo:
			addWrap(l.Texto, true, true)
		case models.DocLinhaSubtitulo:
			addWrap(l.Texto, true, false)
		case models.DocLinhaNegrito:
			addWrap(l.Texto, false, true)
		case models.DocLinhaValor, models.DocLinhaDestaque:
			negrito := l.Tipo == models.DocLinhaDestaque
			n := len(corpo)
			recuo := documentoRecuo(l.Texto, cols)
			if len(recuo)+len(texto)+len(valor)+1 > cols {
				addWrap(l.Texto, false, negrito)
				for _, v := range wrapTextASCII(valor, cols) {
					add(leftRightASCII("", v, cols), false, negrito)
				}
			} else {
				add(recuo+leftRightASCII(texto, valor, cols-len(recuo)), false, negrito)
			}
			for j := n; j < len(corpo); j++ {
				corpo[j].alto = negrito
			}
		case models.DocLinhaCampo:
			// Traço para escrever à mão e uma linha de folga embaixo
			tam := cols - len(texto) - 1
			if tam < 8 {
				addWrap(l.Texto, false, true)
				add(strings.Repeat("_", cols), false, false)
			} else {
				add(texto+" "+strings.Repeat("_", tam), false, true)
			}
			add("", false, false)
		case models.DocLinhaSeparador:
			add(strings.Repeat("-", cols), false, false)
		case models.DocLinhaBranco:
			add("", false, false)
		case models.DocLinhaAssinatura:
			add("", false, false)
			add("", false, false)
			add(strings.Repeat("_", cols), true, false)
			nome := texto
			if nome == "" {
				nome = "Assinatura"
			}
			addWrap(nome, true, false)
		default:
			addWrap(l.Texto, false, false)
		}
	}

	add("", false, false)
	rodape := printedAt.Format("02/01/2006 15:04:05")
	if op := sanitizeOneLineASCII(req.Operador); op != "" {
		rodape = printedAt.Format("02/01/2006 15:04")
		if quem := "Operador: " + op; len(quem)+len(rodape)+1 > cols {
			// Bobina estreita: o nome fica na linha de cima, inteiro.
			addWrap(quem, false, false)
		} else {
			rodape = leftRightASCII(quem, rodape, cols)
		}
	}
	add(rodape, false, false)

	vias := req.Vias
	if len(vias) == 0 {
		return [][]docLinhaImpressa{corpo}
	}
	saida := make([][]docLinhaImpressa, 0, len(vias))
	for _, via := range vias {
		v := make([]docLinhaImpressa, 0, len(corpo)+1)
		v = append(v, corpo...)
		v = append(v, docLinhaImpressa{texto: sanitizeOneLineASCII(via), centro: true, negrito: true})
		saida = append(saida, v)
	}
	return saida
}

func buildEscPOSDocumento(vias [][]docLinhaImpressa, hasMargins bool, margins config.PrinterMargins, maxWidthDots int, cols int) []byte {
	leftDots := 8
	widthDots := maxWidthDots - leftDots
	topLines := 0
	bottomLines := 0
	if hasMargins {
		topLines = mmToLines(margins.TopoMM)
		bottomLines = mmToLines(margins.BaseMM)
	}

	buf := make([]byte, 0, 2048)
	for _, linhas := range vias {
		buf = append(buf, 0x1B, 0x40)
		buf = append(buf, 0x1B, 0x4D, 0x00)
		buf = append(buf, 0x1D, 0x21, 0x00)
		buf = append(buf, 0x1B, 0x32)
		buf = append(buf, 0x1B, 0x74, 0x02)
		buf = append(buf, 0x1D, 0x4C, byte(leftDots%256), byte(leftDots/256))
		buf = append(buf, 0x1D, 0x57, byte(widthDots%256), byte(widthDots/256))
		if topLines > 0 {
			buf = append(buf, 0x1B, 0x64, byte(minInt(topLines, 255)))
		}
		temCabecalho := false
		for _, l := range linhas {
			if l.cabecalho != nil {
				temCabecalho = appendCabecalhoEmpresa(&buf, *l.cabecalho, widthDots)
				continue
			}
			if l.doCabecalho && temCabecalho {
				continue
			}
			if l.negrito {
				buf = append(buf, 0x1B, 0x45, 0x01)
			}
			if l.alto {
				buf = append(buf, 0x1D, 0x21, 0x01)
			}
			texto := l.texto
			if l.centro {
				texto = centerASCII(texto, cols)
			}
			buf = append(buf, encodeCP850(texto)...)
			buf = append(buf, '\n')
			if l.alto {
				buf = append(buf, 0x1D, 0x21, 0x00)
			}
			if l.negrito {
				buf = append(buf, 0x1B, 0x45, 0x00)
			}
		}
		buf = append(buf, '\n', '\n')
		if bottomLines > 0 {
			buf = append(buf, 0x1B, 0x64, byte(minInt(bottomLines, 255)))
		}
		buf = append(buf, 0x1D, 0x56, 0x42, 0x00)
	}
	return buf
}

func buildFallbackDocumentoText(vias [][]docLinhaImpressa, cols int) string {
	var b strings.Builder
	for i, linhas := range vias {
		if i > 0 {
			b.WriteString("\n\n")
		}
		for _, l := range linhas {
			if l.cabecalho != nil {
				continue
			}
			if l.centro {
				b.WriteString(centerASCII(l.texto, cols))
			} else {
				b.WriteString(l.texto)
			}
			b.WriteString("\n")
		}
	}
	return b.String()
}

// PrintDocumento imprime um cupom avulso montado pela tela na impressora do
// usuário (driver) com o cabeçalho da empresa.
func (p *WindowsPrinter) PrintDocumento(ctx context.Context, req models.DocumentoRequest) error {
	printerName, err := p.resolvePrinterName(ctx, req.Driver)
	if err != nil {
		return err
	}
	req.Driver = printerName
	if p.cfg == nil {
		return errors.New("configuração não disponível para carregar parâmetros")
	}
	empresaCfg, ok := p.cfg.GetEmpresaParametros()
	if !ok {
		_, _ = p.cfg.RefreshEmpresaParametros(ctx)
		empresaCfg, ok = p.cfg.GetEmpresaParametros()
		if !ok && !req.SemCabecalho {
			return errors.New("parâmetros da empresa não carregados (http://localhost:2121/v2/parametros)")
		}
	}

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
	if pc, ok := p.cfg.GetPrinterConfig(printerName); ok {
		margins = pc.Margens
		hasMargins = true
	}

	cols := documentoCols(maxWidthDots, maxCols)
	vias := montarLinhasDocumento(req, empresaCfg, time.Now(), cols)
	payload := buildEscPOSDocumento(vias, hasMargins, margins, maxWidthDots, cols)

	if err := ctx.Err(); err != nil {
		return err
	}

	p.logger.Printf("impressão: documento %q impressora_windows=%q modelo=%q vias=%d modo=raw_escpos bytes=%d", req.Titulo, printerName, req.Modelo, len(vias), len(payload))
	if err := printRAW(printerName, payload); err == nil {
		return nil
	}

	fallbackCols := reportFallbackCols(req.Modelo, maxCols)
	textFallback := buildFallbackDocumentoText(montarLinhasDocumento(req, empresaCfg, time.Now(), fallbackCols), fallbackCols)

	tmp, err := os.CreateTemp("", "documento-*.txt")
	if err != nil {
		return fmt.Errorf("erro ao criar arquivo temporário: %w", err)
	}
	tmpPath := tmp.Name()
	_ = tmp.Close()
	defer func() { _ = os.Remove(tmpPath) }()

	if err := os.WriteFile(tmpPath, []byte(textFallback), 0o600); err != nil {
		return fmt.Errorf("erro ao gravar arquivo temporário: %w", err)
	}

	script := fmt.Sprintf(
		"Get-Content -LiteralPath '%s' -Raw -Encoding UTF8 | Out-Printer -Name '%s'",
		escapePSSingleQuoted(tmpPath),
		escapePSSingleQuoted(printerName),
	)

	p.logger.Printf("impressão: documento fallback Out-Printer impressora_windows=%q arquivo=%q", printerName, tmpPath)
	if _, err := runPowerShell(ctx, script); err != nil {
		return fmt.Errorf("falha ao enviar para impressão: %w", err)
	}
	return nil
}
