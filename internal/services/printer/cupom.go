//go:build windows

package printer

import (
	"strings"
	"time"

	"github.com/goopedir/go-impressao/internal/config"
	"github.com/goopedir/go-impressao/internal/models"
	qrcode "github.com/skip2/go-qrcode"
)

// O cupom é impresso dentro de um quadro: ". . . ." em cima/embaixo e ":" nas laterais.
// A largura do quadro é sempre ímpar para os pontos caírem nas mesmas colunas dos ":".
func cupomFrameWidth(cols int) int {
	if cols%2 == 0 {
		return cols - 1
	}
	return cols
}

func cupomBorderLine(w int) string {
	return strings.TrimRight(strings.Repeat(". ", (w+1)/2), " ")
}

func cupomFramedText(text string, w int) string {
	inner := w - 4
	pad := inner - len(text)
	if pad < 0 {
		pad = 0
	}
	left := pad / 2
	return ": " + strings.Repeat(" ", left) + text + strings.Repeat(" ", pad-left) + " :"
}

func cupomChamadaCodigo(c *models.ConferenciaCupom) string {
	site := sanitizeOneLineASCII(c.Site)
	if site == "" {
		return "Use o codigo no site:"
	}
	return "Use o codigo no site " + site + ":"
}

// cupomValidadeLinhas devolve as linhas da validade; inner é a largura útil do quadro.
// Em bobina estreita (56/58mm) a frase longa quebraria no meio, então usa a curta.
func cupomValidadeLinhas(c *models.ConferenciaCupom, inner int) []string {
	validade := formatCupomValidade(c.Validade)
	if validade == "" {
		return nil
	}
	return []string{cupomTextoQueCabe(inner, "Oferta valida no seu proximo pedido", "Valida no proximo pedido"), "ate " + validade}
}

// cupomTextoQueCabe devolve a primeira opção que cabe numa linha; se nenhuma couber, a última.
func cupomTextoQueCabe(inner int, opcoes ...string) string {
	for _, o := range opcoes {
		if len(o) <= inner {
			return o
		}
	}
	return opcoes[len(opcoes)-1]
}

// cupomCodigoSize escolhe o tamanho do código: largura+altura dupla quando cabe
// numa linha; senão só altura dupla, para o código não quebrar no meio.
func cupomCodigoSize(codigo string, inner int) byte {
	if len(codigo)*2 <= inner {
		return 0x11
	}
	return 0x01
}

func formatCupomValidade(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	for _, layout := range []string{"2006-01-02", "2006-01-02 15:04:05", "2006-01-02T15:04:05", time.RFC3339} {
		if t, err := time.Parse(layout, s); err == nil {
			return t.Format("02/01/2006")
		}
	}
	return sanitizeOneLineASCII(s)
}

func cupomChamadaQR(inner int) string {
	return cupomTextoQueCabe(inner, "Aponte a camera para o QR Code:", "Aponte a camera no QR Code:", "Leia o QR Code:")
}

func cupomQRModuleSize(cols int) int {
	if cols < 40 {
		return 4
	}
	return 5
}

func cupomCharWidthDots(fontStyle conferenciaFontStyle) int {
	if fontStyle.font == 0x01 {
		return 9
	}
	return 12
}

// appendCupomFramedLine imprime ": texto :". size segue o GS ! (0x01 altura dupla, 0x11 largura+altura);
// os ":" acompanham só a altura para a lateral não abrir buraco.
func appendCupomFramedLine(buf *[]byte, text string, w int, bold bool, size byte, base conferenciaFontStyle) {
	widthMul := 1 + int(size>>4)
	inner := w - 4
	lines := wrapTextASCII(sanitizeTextASCII(text), inner/widthMul)
	if len(lines) == 0 {
		lines = []string{""}
	}
	sideSize := (size | base.size) & 0x0F
	textSize := size | base.size
	for _, l := range lines {
		pad := inner - len(l)*widthMul
		if pad < 0 {
			pad = 0
		}
		left := pad / 2
		*buf = append(*buf, 0x1D, 0x21, sideSize)
		*buf = append(*buf, encodeCP850(": "+strings.Repeat(" ", left))...)
		if bold {
			*buf = append(*buf, 0x1B, 0x45, 0x01)
		}
		*buf = append(*buf, 0x1D, 0x21, textSize)
		*buf = append(*buf, encodeCP850(l)...)
		*buf = append(*buf, 0x1D, 0x21, sideSize)
		if bold {
			*buf = append(*buf, 0x1B, 0x45, 0x00)
		}
		*buf = append(*buf, encodeCP850(strings.Repeat(" ", pad-left)+" :")...)
		*buf = append(*buf, '\n')
	}
	appendConferenciaFont(buf, base)
}

// buildCupomQRRaster desenha o QR Code como imagem (GS v 0) já com os ":" das laterais,
// para o quadro continuar fechado na altura do QR.
func buildCupomQRRaster(data string, w int, charW int, module int) ([]byte, bool) {
	q, err := qrcode.New(data, qrcode.Medium)
	if err != nil {
		return nil, false
	}
	q.DisableBorder = true
	bitmap := q.Bitmap()
	qrDots := len(bitmap) * module

	const padY = 10
	widthDots := w * charW
	if qrDots+4*charW > widthDots {
		return nil, false
	}
	heightDots := qrDots + 2*padY
	widthBytes := (widthDots + 7) / 8
	raster := make([]byte, widthBytes*heightDots)
	set := func(x, y int) {
		if x < 0 || y < 0 || x >= widthDots || y >= heightDots {
			return
		}
		raster[y*widthBytes+x/8] |= 0x80 >> (x % 8)
	}

	offX := (widthDots - qrDots) / 2
	for my, row := range bitmap {
		for mx, black := range row {
			if !black {
				continue
			}
			for dy := 0; dy < module; dy++ {
				for dx := 0; dx < module; dx++ {
					set(offX+mx*module+dx, padY+my*module+dy)
				}
			}
		}
	}

	// ":" a cada meia linha de texto (~15 dots), no centro da primeira e da última coluna.
	for _, cx := range []int{charW / 2, (w-1)*charW + charW/2} {
		for y := 6; y < heightDots; y += 15 {
			for dy := 0; dy < 3; dy++ {
				for dx := -1; dx <= 1; dx++ {
					set(cx+dx, y+dy)
				}
			}
		}
	}

	cmd := make([]byte, 0, 8+len(raster))
	cmd = append(cmd, 0x1D, 0x76, 0x30, 0x00)
	cmd = append(cmd, byte(widthBytes%256), byte(widthBytes/256))
	cmd = append(cmd, byte(heightDots%256), byte(heightDots/256))
	cmd = append(cmd, raster...)
	return cmd, true
}

// appendEscPOSCupom imprime o cupom dentro do quadro pontilhado.
func appendEscPOSCupom(buf *[]byte, c *models.ConferenciaCupom, cols int, fontStyle conferenciaFontStyle) {
	if !c.Ativo() {
		return
	}
	w := cupomFrameWidth(cols)
	line := func(text string, bold bool, size byte) {
		appendCupomFramedLine(buf, text, w, bold, size, fontStyle)
	}

	*buf = append(*buf, '\n')
	*buf = append(*buf, 0x1B, 0x61, 0x00)
	*buf = append(*buf, encodeCP850(cupomBorderLine(w))...)
	*buf = append(*buf, '\n')
	line("", false, 0)

	if titulo := strings.ToUpper(sanitizeOneLineASCII(c.Titulo)); titulo != "" {
		line(titulo, true, 0x01)
	}
	if c.Descricao != "" {
		line(c.Descricao, true, 0)
	}
	line("", false, 0)

	line(cupomChamadaCodigo(c), false, 0)
	codigo := strings.ToUpper(sanitizeOneLineASCII(c.Codigo))
	line(codigo, true, cupomCodigoSize(codigo, w-4))

	if qr := sanitizeOneLineASCII(c.QRCode); qr != "" {
		line("", false, 0)
		line(cupomChamadaQR(w-4), false, 0)
		if raster, ok := buildCupomQRRaster(qr, w, cupomCharWidthDots(fontStyle), cupomQRModuleSize(cols)); ok {
			*buf = append(*buf, raster...)
		} else {
			*buf = append(*buf, 0x1B, 0x61, 0x01)
			appendEscPOSQRCode(buf, qr, byte(cupomQRModuleSize(cols)))
			*buf = append(*buf, '\n')
			*buf = append(*buf, 0x1B, 0x61, 0x00)
		}
	}

	line("", false, 0)
	for _, l := range cupomValidadeLinhas(c, w-4) {
		line(l, false, 0)
	}
	line("Confira as regras no site.", false, 0)

	if c.Mensagem != "" {
		line("", false, 0)
		for _, block := range strings.Split(sanitizeTextASCII(c.Mensagem), "\n") {
			line(block, true, 0)
		}
	}

	line("", false, 0)
	*buf = append(*buf, encodeCP850(cupomBorderLine(w))...)
	*buf = append(*buf, '\n')
}

// writeFallbackCupom é a versão em texto puro (preview/histórico); o QR vira o link.
func writeFallbackCupom(b *strings.Builder, c *models.ConferenciaCupom, cols int) {
	if !c.Ativo() {
		return
	}
	w := cupomFrameWidth(cols)
	line := func(text string) {
		lines := wrapTextASCII(sanitizeTextASCII(text), w-4)
		if len(lines) == 0 {
			lines = []string{""}
		}
		for _, l := range lines {
			b.WriteString(cupomFramedText(l, w))
			b.WriteString("\n")
		}
	}

	b.WriteString("\n")
	b.WriteString(cupomBorderLine(w))
	b.WriteString("\n")
	line("")
	if titulo := strings.ToUpper(sanitizeOneLineASCII(c.Titulo)); titulo != "" {
		line(titulo)
	}
	if c.Descricao != "" {
		line(c.Descricao)
	}
	line("")
	line(cupomChamadaCodigo(c))
	line(strings.ToUpper(sanitizeOneLineASCII(c.Codigo)))
	if qr := sanitizeOneLineASCII(c.QRCode); qr != "" {
		line("")
		line("QR Code:")
		line(qr)
	}
	line("")
	for _, l := range cupomValidadeLinhas(c, w-4) {
		line(l)
	}
	line("Confira as regras no site.")
	if c.Mensagem != "" {
		line("")
		for _, block := range strings.Split(sanitizeTextASCII(c.Mensagem), "\n") {
			line(block)
		}
	}
	line("")
	b.WriteString(cupomBorderLine(w))
	b.WriteString("\n")
}

// buildEscPOSCupomTicket imprime o cupom sozinho (cabeçalho da empresa + quadro + corte),
// usado quando a config da conferência pede o cupom separado.
func buildEscPOSCupomTicket(c *models.ConferenciaCupom, empresaCfg config.EmpresaParametros, hasMargins bool, margins config.PrinterMargins, maxWidthDots int, cols int, conferenciaCfg config.ConferenciaConfig) []byte {
	leftDots := 8
	widthDots := maxWidthDots - leftDots
	fontStyle := conferenciaFont(conferenciaCfg)

	buf := make([]byte, 0, 1024)
	buf = append(buf, 0x1B, 0x40)
	buf = append(buf, 0x1B, 0x32)
	buf = append(buf, 0x1B, 0x74, 0x02)
	appendConferenciaFont(&buf, fontStyle)
	buf = append(buf, 0x1D, 0x4C, byte(leftDots%256), byte(leftDots/256))
	buf = append(buf, 0x1D, 0x57, byte(widthDots%256), byte(widthDots/256))
	if hasMargins {
		if topLines := mmToLines(margins.TopoMM); topLines > 0 {
			buf = append(buf, 0x1B, 0x64, byte(minInt(topLines, 255)))
		}
	}

	if !appendCabecalhoEmpresa(&buf, empresaCfg, widthDots) {
		buf = append(buf, 0x1B, 0x61, 0x01)
		buf = append(buf, 0x1B, 0x45, 0x01)
		for _, line := range empresaHeaderLines(empresaCfg) {
			for _, l := range wrapTextASCII(line, cols) {
				buf = append(buf, encodeCP850(centerASCII(l, cols))...)
				buf = append(buf, '\n')
			}
		}
		buf = append(buf, 0x1B, 0x45, 0x00)
	}
	buf = append(buf, 0x1B, 0x61, 0x00)

	appendEscPOSCupom(&buf, c, cols, fontStyle)

	if hasMargins {
		if bottomLines := mmToLines(margins.BaseMM); bottomLines > 0 {
			buf = append(buf, 0x1B, 0x64, byte(minInt(bottomLines, 255)))
		}
	}
	buf = append(buf, 0x1D, 0x56, 0x42, 0x00)
	return buf
}

func buildFallbackCupomTicket(c *models.ConferenciaCupom, empresaCfg config.EmpresaParametros, cols int) string {
	var b strings.Builder
	b.WriteString("\n")
	for _, line := range empresaHeaderLines(empresaCfg) {
		for _, l := range wrapTextASCII(line, cols) {
			b.WriteString(centerASCII(l, cols))
			b.WriteString("\n")
		}
	}
	writeFallbackCupom(&b, c, cols)
	return b.String()
}

// buildCuponsLote monta a impressão dos cupons avulsos: cada cupom "quantidade" vezes,
// cada cópia num ticket próprio (cabeçalho da empresa + quadro + corte).
func buildCuponsLote(req models.CuponsRequest, empresaCfg config.EmpresaParametros, hasMargins bool, margins config.PrinterMargins, maxWidthDots int, cols int, conferenciaCfg config.ConferenciaConfig) ([]byte, string) {
	var payload []byte
	var text strings.Builder
	for i := range req.Cupons {
		c := &req.Cupons[i]
		ticket := buildEscPOSCupomTicket(c, empresaCfg, hasMargins, margins, maxWidthDots, cols, conferenciaCfg)
		fallback := buildFallbackCupomTicket(c, empresaCfg, cols)
		for n := 0; n < req.Quantidade; n++ {
			payload = append(payload, ticket...)
			text.WriteString(fallback)
			text.WriteString("\n\n")
		}
	}
	return payload, text.String()
}
