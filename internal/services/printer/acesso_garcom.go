//go:build windows

package printer

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/goopedir/go-impressao/internal/config"
	"github.com/goopedir/go-impressao/internal/models"
	qrcode "github.com/skip2/go-qrcode"
)

// PrintAcessoGarcom imprime a comandinha do garçom: nome em cima, QR Code da
// Wi-Fi e, embaixo, o QR Code que abre o sistema já logado.
func (p *WindowsPrinter) PrintAcessoGarcom(ctx context.Context, req models.AcessoGarcomRequest) error {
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
		empresaCfg, _ = p.cfg.GetEmpresaParametros()
	}

	payload := buildEscPOSAcessoGarcom(req, empresaCfg, hasMargins, margins, maxWidthDots, maxCols)
	if err := ctx.Err(); err != nil {
		return err
	}

	p.logger.Printf("impressão: acesso garçom impressora_windows=%q modelo=%q nome=%q modo=raw_escpos bytes=%d", printerName, req.Modelo, req.Nome, len(payload))
	if err := printRAW(printerName, payload); err == nil {
		return nil
	}

	// Sem RAW o QR não sai: imprime ao menos o texto (rede, senha e endereço).
	tmp, err := os.CreateTemp("", "acesso-garcom-*.txt")
	if err != nil {
		return fmt.Errorf("erro ao criar arquivo temporário: %w", err)
	}
	tmpPath := tmp.Name()
	_ = tmp.Close()
	defer func() { _ = os.Remove(tmpPath) }()

	if err := os.WriteFile(tmpPath, []byte(buildFallbackAcessoGarcom(req, empresaCfg, maxCols)), 0o600); err != nil {
		return fmt.Errorf("erro ao gravar arquivo temporário: %w", err)
	}
	script := fmt.Sprintf(
		"Get-Content -LiteralPath '%s' -Raw -Encoding UTF8 | Out-Printer -Name '%s'",
		escapePSSingleQuoted(tmpPath),
		escapePSSingleQuoted(printerName),
	)
	p.logger.Printf("impressão: acesso garçom fallback Out-Printer impressora_windows=%q", printerName)
	if _, err := runPowerShell(ctx, script); err != nil {
		return fmt.Errorf("falha ao enviar para impressão: %w", err)
	}
	return nil
}

// buildQRRasterCentralizado desenha o QR Code como imagem (GS v 0) centralizada
// na largura da bobina. Diminui o módulo até caber; false se não couber nem com 2.
func buildQRRasterCentralizado(data string, widthDots int, module int) ([]byte, bool) {
	if data == "" || widthDots <= 0 {
		return nil, false
	}
	q, err := qrcode.New(data, qrcode.Medium)
	if err != nil {
		return nil, false
	}
	q.DisableBorder = true
	bitmap := q.Bitmap()
	for module > 2 && len(bitmap)*module > widthDots-16 {
		module--
	}
	qrDots := len(bitmap) * module
	if qrDots > widthDots {
		return nil, false
	}

	widthBytes := (widthDots + 7) / 8
	heightDots := qrDots
	raster := make([]byte, widthBytes*heightDots)
	offX := (widthDots - qrDots) / 2
	for my, row := range bitmap {
		for mx, black := range row {
			if !black {
				continue
			}
			for dy := 0; dy < module; dy++ {
				y := my*module + dy
				for dx := 0; dx < module; dx++ {
					x := offX + mx*module + dx
					raster[y*widthBytes+x/8] |= 0x80 >> (x % 8)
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

func acessoGarcomQRModulo(maxCols int) int {
	if maxCols < 40 {
		return 5
	}
	return 7
}

func buildEscPOSAcessoGarcom(req models.AcessoGarcomRequest, empresaCfg config.EmpresaParametros, hasMargins bool, margins config.PrinterMargins, maxWidthDots int, cols int) []byte {
	leftDots := 8
	widthDots := maxWidthDots - leftDots
	module := acessoGarcomQRModulo(cols)

	buf := make([]byte, 0, 16*1024)
	buf = append(buf, 0x1B, 0x40)       // init
	buf = append(buf, 0x1B, 0x32)       // espaçamento padrão
	buf = append(buf, 0x1B, 0x74, 0x02) // CP850
	buf = append(buf, 0x1D, 0x4C, byte(leftDots%256), byte(leftDots/256))
	buf = append(buf, 0x1D, 0x57, byte(widthDots%256), byte(widthDots/256))
	if hasMargins {
		if topLines := mmToLines(margins.TopoMM); topLines > 0 {
			buf = append(buf, 0x1B, 0x64, byte(minInt(topLines, 255)))
		}
	}

	center := func() { buf = append(buf, 0x1B, 0x61, 0x01) }
	bold := func(on bool) {
		if on {
			buf = append(buf, 0x1B, 0x45, 0x01)
		} else {
			buf = append(buf, 0x1B, 0x45, 0x00)
		}
	}
	size := func(s byte) { buf = append(buf, 0x1D, 0x21, s) }
	text := func(s string, width int) {
		for _, l := range wrapTextASCII(sanitizeOneLineASCII(s), width) {
			buf = append(buf, encodeCP850(l)...)
			buf = append(buf, '\n')
		}
	}
	separador := func() {
		buf = append(buf, encodeCP850(strings.Repeat("-", cols))...)
		buf = append(buf, '\n')
	}
	qr := func(data string) {
		if raster, ok := buildQRRasterCentralizado(data, widthDots, module); ok {
			buf = append(buf, raster...)
			buf = append(buf, '\n')
			return
		}
		appendEscPOSQRCode(&buf, data, byte(minInt(module, 8)))
		buf = append(buf, '\n')
	}

	center()
	if empresa := sanitizeOneLineASCII(empresaCfg.Nome); empresa != "" {
		text(empresa, cols)
	}
	bold(true)
	size(0x11)
	text(strings.ToUpper(req.Nome), cols/2)
	size(0x00)
	bold(false)

	if req.WifiQRCode != "" {
		separador()
		bold(true)
		size(0x01)
		text("WI-FI", cols)
		size(0x00)
		bold(false)
		qr(req.WifiQRCode)
		if req.WifiNome != "" {
			text("Rede: "+req.WifiNome, cols)
		}
		if req.WifiSenha != "" {
			text("Senha: "+req.WifiSenha, cols)
		}
	}

	if req.LoginQRCode != "" {
		separador()
		bold(true)
		size(0x01)
		text("ACESSO AO SISTEMA", cols)
		size(0x00)
		bold(false)
		qr(req.LoginQRCode)
		text("Leia o QR Code para entrar direto", cols)
		if req.LoginURL != "" {
			text(req.LoginURL, cols)
		}
		if req.Usuario != "" {
			text("Usuario: "+req.Usuario, cols)
		}
		if req.Senha != "" {
			bold(true)
			text("Senha: "+req.Senha, cols)
			bold(false)
		}
	}
	separador()
	text("Guarde este papel.", cols)

	buf = append(buf, 0x1B, 0x61, 0x00)
	if hasMargins {
		if bottomLines := mmToLines(margins.BaseMM); bottomLines > 0 {
			buf = append(buf, 0x1B, 0x64, byte(minInt(bottomLines, 255)))
		}
	}
	buf = append(buf, 0x1D, 0x56, 0x42, 0x00) // corte
	return buf
}

// buildFallbackAcessoGarcom é a versão em texto puro (sem QR Code).
func buildFallbackAcessoGarcom(req models.AcessoGarcomRequest, empresaCfg config.EmpresaParametros, cols int) string {
	var b strings.Builder
	line := func(s string) {
		for _, l := range wrapTextASCII(sanitizeOneLineASCII(s), cols) {
			b.WriteString(centerASCII(l, cols))
			b.WriteString("\n")
		}
	}
	sep := strings.Repeat("-", cols) + "\n"

	if empresa := sanitizeOneLineASCII(empresaCfg.Nome); empresa != "" {
		line(empresa)
	}
	line(strings.ToUpper(req.Nome))
	if req.WifiNome != "" || req.WifiSenha != "" {
		b.WriteString(sep)
		line("WI-FI")
		if req.WifiNome != "" {
			line("Rede: " + req.WifiNome)
		}
		if req.WifiSenha != "" {
			line("Senha: " + req.WifiSenha)
		}
	}
	b.WriteString(sep)
	line("ACESSO AO SISTEMA")
	if req.LoginURL != "" {
		line(req.LoginURL)
	}
	if req.Usuario != "" {
		line("Usuario: " + req.Usuario)
	}
	if req.Senha != "" {
		line("Senha: " + req.Senha)
	}
	b.WriteString(sep)
	line("Guarde este papel.")
	return b.String()
}
