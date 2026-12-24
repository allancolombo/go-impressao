// Package cabecalho desenha o cabeçalho dos cupons (logo + dados da empresa)
// como imagem preto e branco. A mesma imagem vai para a impressora (GS v 0) e
// para o preview da tela de configuração, então o que se vê é o que sai.
package cabecalho

import (
	"bytes"
	"encoding/base64"
	"errors"
	"image"
	"image/color"
	_ "image/gif"
	_ "image/jpeg"
	"image/png"
	"strings"
	"sync"

	"github.com/goopedir/go-impressao/internal/config"
	xdraw "golang.org/x/image/draw"
	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

const (
	DotsPorMM = 8
	// Largura útil que os cupons usam (GS L 8 + GS W largura-8).
	LarguraDots80 = 576 - 8
	LarguraDots58 = 384 - 8

	gapLogoTexto = 10
	gapLinhas    = 3
	alturaMaxima = 1000
	logoMaxDots  = 576
)

// LarguraDots devolve a largura útil da bobina.
func LarguraDots(estreita bool) int {
	if estreita {
		return LarguraDots58
	}
	return LarguraDots80
}

// Estreita diz se a largura em dots é de bobina 56/58 mm.
func Estreita(widthDots int) bool {
	return widthDots <= 384
}

// Linha é uma informação do cabeçalho antes da quebra.
type Linha struct {
	Texto string
	Nome  bool // linha do nome (usa o tamanho/negrito do nome)
}

// Linhas devolve as informações escolhidas no layout, na ordem do cupom.
func Linhas(e config.EmpresaParametros, l config.CabecalhoLayout) []Linha {
	out := make([]Linha, 0, 8)
	add := func(s string, nome bool) {
		s = strings.Join(strings.Fields(s), " ")
		if s != "" {
			out = append(out, Linha{Texto: s, Nome: nome})
		}
	}

	nome := strings.TrimSpace(e.Nome)
	razao := strings.TrimSpace(e.Razao)
	if l.MostrarNome {
		if nome != "" {
			add(nome, true)
		} else if !l.MostrarRazao {
			add(razao, true)
		}
	}
	if l.MostrarRazao && razao != "" && !(l.MostrarNome && strings.EqualFold(nome, razao)) {
		add(razao, !l.MostrarNome || nome == "")
	}

	cnpj := strings.TrimSpace(e.CNPJ)
	ie := strings.TrimSpace(string(e.IE))
	cnpjTxt, ieTxt := "", ""
	if l.MostrarCNPJ && cnpj != "" {
		cnpjTxt = "CNPJ: " + cnpj
	}
	if l.MostrarIE && ie != "" {
		ieTxt = "IE: " + ie
	}
	if l.CNPJIEMesmaLinha && cnpjTxt != "" && ieTxt != "" {
		add(cnpjTxt+" - "+ieTxt, false)
	} else {
		add(cnpjTxt, false)
		add(ieTxt, false)
	}

	if l.MostrarEndereco {
		add(EnderecoLinha(e), false)
	}
	for _, extra := range strings.Split(l.TextoExtra, "\n") {
		add(extra, false)
	}
	return out
}

// EnderecoLinha junta rua, bairro, cidade/UF e CEP.
func EnderecoLinha(e config.EmpresaParametros) string {
	parts := make([]string, 0, 4)
	if v := strings.TrimSpace(e.Rua); v != "" {
		parts = append(parts, v)
	}
	if v := strings.TrimSpace(e.Bairro); v != "" {
		parts = append(parts, v)
	}
	cidade := strings.TrimSpace(e.Cidade)
	estado := strings.TrimSpace(e.Estado)
	switch {
	case cidade != "" && estado != "":
		parts = append(parts, cidade+"/"+estado)
	case cidade != "":
		parts = append(parts, cidade)
	case estado != "":
		parts = append(parts, estado)
	}
	endereco := strings.Join(parts, ", ")
	if cep := strings.TrimSpace(string(e.CEP)); cep != "" {
		if endereco != "" {
			endereco += " - "
		}
		endereco += "CEP " + cep
	}
	return endereco
}

// ---------- fontes ----------

var (
	fontesOnce sync.Once
	fonteReg   *opentype.Font
	fonteBold  *opentype.Font
	fontesErr  error

	facesMu sync.Mutex
	faces   = map[faceKey]font.Face{}

	// font.Face do opentype não pode ser usada por duas goroutines ao mesmo
	// tempo (preview e impressão), então o desenho é um de cada vez.
	renderMu sync.Mutex
)

type faceKey struct {
	bold bool
	size int
}

func carregarFontes() error {
	fontesOnce.Do(func() {
		fonteReg, fontesErr = opentype.Parse(goregular.TTF)
		if fontesErr != nil {
			return
		}
		fonteBold, fontesErr = opentype.Parse(gobold.TTF)
	})
	return fontesErr
}

func face(bold bool, size int) (font.Face, error) {
	if err := carregarFontes(); err != nil {
		return nil, err
	}
	facesMu.Lock()
	defer facesMu.Unlock()
	k := faceKey{bold, size}
	if f, ok := faces[k]; ok {
		return f, nil
	}
	src := fonteReg
	if bold {
		src = fonteBold
	}
	f, err := opentype.NewFace(src, &opentype.FaceOptions{Size: float64(size), DPI: 72, Hinting: font.HintingFull})
	if err != nil {
		return nil, err
	}
	faces[k] = f
	return f, nil
}

// Tamanhos em dots (203 dpi). A fonte A da impressora tem 24 dots de altura.
func tamanhoNome(s string) int {
	switch s {
	case "normal":
		return 26
	case "muito_grande":
		return 44
	default:
		return 34
	}
}

func tamanhoTexto(s string) int {
	switch s {
	case "pequeno":
		return 19
	case "grande":
		return 26
	default:
		return 22
	}
}

// ---------- logo ----------

// DecodificarLogo lê o base64 (PNG/JPG/GIF) da config.
func DecodificarLogo(b64 string) (image.Image, error) {
	b64 = strings.TrimSpace(b64)
	if i := strings.Index(b64, ","); i >= 0 && strings.HasPrefix(b64, "data:") {
		b64 = b64[i+1:]
	}
	if b64 == "" {
		return nil, nil
	}
	raw, err := base64.StdEncoding.DecodeString(b64)
	if err != nil {
		return nil, errors.New("logo inválida (base64)")
	}
	img, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		return nil, errors.New("logo inválida (use PNG, JPG ou GIF)")
	}
	return img, nil
}

// NormalizarLogo reduz a logo para no máximo 576 px de largura e devolve PNG em
// base64, para a config não guardar foto de vários MB.
func NormalizarLogo(b64 string) (string, error) {
	img, err := DecodificarLogo(b64)
	if err != nil || img == nil {
		return "", err
	}
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	if w <= 0 || h <= 0 {
		return "", errors.New("logo vazia")
	}
	nw, nh := w, h
	if w > logoMaxDots {
		nw = logoMaxDots
		nh = h * logoMaxDots / w
		if nh < 1 {
			nh = 1
		}
	}
	// Tons de cinza sobre fundo branco: é o que a térmica usa (o corte em preto
	// e branco fica para a impressão, com o limiar da tela) e ocupa bem menos.
	r := image.NewNRGBA(image.Rect(0, 0, nw, nh))
	xdraw.CatmullRom.Scale(r, r.Bounds(), img, b, xdraw.Src, nil)
	cinza := image.NewGray(r.Bounds())
	for y := 0; y < nh; y++ {
		for x := 0; x < nw; x++ {
			c := r.NRGBAAt(x, y)
			a := float64(c.A) / 255.0
			lum := 0.299*float64(c.R) + 0.587*float64(c.G) + 0.114*float64(c.B)
			cinza.SetGray(x, y, color.Gray{uint8(lum*a + 255*(1-a) + 0.5)})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, cinza); err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(buf.Bytes()), nil
}

// logoPB escala a logo para a largura pedida e devolve em preto e branco
// (fundo transparente vira branco).
func logoPB(img image.Image, larguraDots int, limiar int) *image.Gray {
	b := img.Bounds()
	if b.Dx() <= 0 || b.Dy() <= 0 || larguraDots <= 0 {
		return nil
	}
	altura := b.Dy() * larguraDots / b.Dx()
	if altura < 1 {
		altura = 1
	}
	if altura > alturaMaxima/2 {
		altura = alturaMaxima / 2
		larguraDots = b.Dx() * altura / b.Dy()
		if larguraDots < 1 {
			larguraDots = 1
		}
	}
	rgba := image.NewNRGBA(image.Rect(0, 0, larguraDots, altura))
	xdraw.CatmullRom.Scale(rgba, rgba.Bounds(), img, b, xdraw.Src, nil)

	out := image.NewGray(rgba.Bounds())
	for y := 0; y < altura; y++ {
		for x := 0; x < larguraDots; x++ {
			c := rgba.NRGBAAt(x, y)
			a := float64(c.A) / 255.0
			lum := 0.299*float64(c.R) + 0.587*float64(c.G) + 0.114*float64(c.B)
			lum = lum*a + 255*(1-a)
			if lum < float64(limiar) {
				out.SetGray(x, y, color.Gray{0})
			} else {
				out.SetGray(x, y, color.Gray{255})
			}
		}
	}
	return out
}

// ---------- desenho ----------

type linhaPronta struct {
	texto string
	face  font.Face
	alt   int // altura da linha em dots
	asc   int
}

func quebrar(texto string, f font.Face, largura int) []string {
	palavras := strings.Fields(texto)
	if len(palavras) == 0 {
		return nil
	}
	medir := func(s string) int { return font.MeasureString(f, s).Ceil() }
	var out []string
	atual := ""
	for _, p := range palavras {
		// Palavra maior que a linha: corta por letra
		for medir(p) > largura && len([]rune(p)) > 1 {
			r := []rune(p)
			n := len(r) - 1
			for n > 1 && medir(string(r[:n])) > largura {
				n--
			}
			if atual != "" {
				out = append(out, atual)
				atual = ""
			}
			out = append(out, string(r[:n]))
			p = string(r[n:])
		}
		if atual == "" {
			atual = p
			continue
		}
		if medir(atual+" "+p) <= largura {
			atual += " " + p
			continue
		}
		out = append(out, atual)
		atual = p
	}
	if atual != "" {
		out = append(out, atual)
	}
	return out
}

func montarLinhas(linhas []Linha, l config.CabecalhoLayout, largura int) ([]linhaPronta, error) {
	fNome, err := face(l.NomeNegrito, tamanhoNome(l.NomeTamanho))
	if err != nil {
		return nil, err
	}
	fTexto, err := face(false, tamanhoTexto(l.TextoTamanho))
	if err != nil {
		return nil, err
	}
	var out []linhaPronta
	for _, ln := range linhas {
		f := fTexto
		if ln.Nome {
			f = fNome
		}
		m := f.Metrics()
		asc := m.Ascent.Ceil()
		alt := asc + m.Descent.Ceil()
		for _, parte := range quebrar(ln.Texto, f, largura) {
			out = append(out, linhaPronta{texto: parte, face: f, alt: alt, asc: asc})
		}
	}
	return out, nil
}

func alturaBloco(ls []linhaPronta) int {
	h := 0
	for i, l := range ls {
		if i > 0 {
			h += gapLinhas
		}
		h += l.alt
	}
	return h
}

func desenharTexto(dst *image.Gray, ls []linhaPronta, x0, y0, largura int, centro bool) {
	y := y0
	for i, l := range ls {
		if i > 0 {
			y += gapLinhas
		}
		x := x0
		if centro {
			w := font.MeasureString(l.face, l.texto).Ceil()
			x = x0 + (largura-w)/2
			if x < x0 {
				x = x0
			}
		}
		d := &font.Drawer{Dst: dst, Src: image.Black, Face: l.face, Dot: fixed.P(x, y+l.asc)}
		d.DrawString(l.texto)
		y += l.alt
	}
}

// Render desenha o cabeçalho na largura útil da bobina (widthDots). Devolve nil
// quando não há nada para imprimir.
func Render(e config.EmpresaParametros, c config.CabecalhoConfig, widthDots int) (*image.Gray, error) {
	renderMu.Lock()
	defer renderMu.Unlock()

	c = config.NormalizeCabecalhoConfig(c)
	l := c.Layout(Estreita(widthDots))
	if widthDots < 64 {
		widthDots = 64
	}

	var logo *image.Gray
	if l.LogoPosicao != config.LogoPosicaoNenhuma && c.LogoBase64 != "" {
		img, err := DecodificarLogo(c.LogoBase64)
		if err != nil {
			return nil, err
		}
		if img != nil {
			lw := l.LogoLarguraMM * DotsPorMM
			maxW := widthDots
			if l.LogoPosicao == config.LogoPosicaoEsquerda {
				maxW = widthDots * 6 / 10
			}
			if lw > maxW {
				lw = maxW
			}
			logo = logoPB(img, lw, c.LogoLimiar)
		}
	}

	infos := Linhas(e, l)
	lado := logo != nil && l.LogoPosicao == config.LogoPosicaoEsquerda

	textoX, textoW := 0, widthDots
	if lado {
		textoX = logo.Bounds().Dx() + gapLogoTexto
		textoW = widthDots - textoX
	}
	linhas, err := montarLinhas(infos, l, textoW)
	if err != nil {
		return nil, err
	}
	hTexto := alturaBloco(linhas)

	var altura int
	switch {
	case logo == nil:
		altura = hTexto
	case lado:
		altura = maxInt(logo.Bounds().Dy(), hTexto)
	default:
		altura = logo.Bounds().Dy()
		if hTexto > 0 {
			altura += gapLogoTexto + hTexto
		}
	}
	if altura <= 0 {
		return nil, nil
	}
	altura += 4 // folga para descendentes
	if altura > alturaMaxima {
		altura = alturaMaxima
	}

	dst := image.NewGray(image.Rect(0, 0, widthDots, altura))
	for i := range dst.Pix {
		dst.Pix[i] = 255
	}

	centro := l.Alinhamento != "esquerda"
	switch {
	case logo == nil:
		desenharTexto(dst, linhas, 0, 0, widthDots, centro)
	case lado:
		ly := (altura - 4 - logo.Bounds().Dy()) / 2
		xdraw.Draw(dst, logo.Bounds().Add(image.Pt(0, ly)), logo, image.Point{}, xdraw.Src)
		desenharTexto(dst, linhas, textoX, (altura-4-hTexto)/2, textoW, false)
	default:
		lx := (widthDots - logo.Bounds().Dx()) / 2
		xdraw.Draw(dst, logo.Bounds().Add(image.Pt(lx, 0)), logo, image.Point{}, xdraw.Src)
		desenharTexto(dst, linhas, 0, logo.Bounds().Dy()+gapLogoTexto, widthDots, centro)
	}

	// Térmica só tem preto ou branco: fixa o corte aqui para o preview mostrar
	// exatamente os pontos que serão queimados.
	for i, v := range dst.Pix {
		if v < 128 {
			dst.Pix[i] = 0
		} else {
			dst.Pix[i] = 255
		}
	}
	return dst, nil
}

// EscPOS converte a imagem em GS v 0 (raster), alinhada à esquerda da área útil.
func EscPOS(img *image.Gray) []byte {
	if img == nil {
		return nil
	}
	w := img.Bounds().Dx()
	h := img.Bounds().Dy()
	wb := (w + 7) / 8
	data := make([]byte, wb*h)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			if img.GrayAt(img.Bounds().Min.X+x, img.Bounds().Min.Y+y).Y < 128 {
				data[y*wb+x/8] |= 0x80 >> (x % 8)
			}
		}
	}
	cmd := make([]byte, 0, len(data)+16)
	cmd = append(cmd, 0x1B, 0x61, 0x00)
	cmd = append(cmd, 0x1D, 0x76, 0x30, 0x00)
	cmd = append(cmd, byte(wb%256), byte(wb/256), byte(h%256), byte(h/256))
	cmd = append(cmd, data...)
	return cmd
}

// PNG devolve a imagem do cabeçalho para o preview.
func PNG(img *image.Gray) ([]byte, error) {
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
