package handlers

import (
	"encoding/json"
	"io"
	"net/http"
	"strconv"

	"github.com/goopedir/go-impressao/internal/config"
	"github.com/goopedir/go-impressao/internal/services/cabecalho"
)

// Tela do layout do cabeçalho dos cupons (logo + dados da empresa), com preview
// gerado pelo mesmo desenho que vai para a impressora.

func (h *ConfigHandler) registerCabecalho(mux *http.ServeMux) {
	mux.HandleFunc("/config/cabecalho", h.handleCabecalhoPage)
	mux.HandleFunc("/config/cabecalho/dados", h.handleCabecalhoDados)
	mux.HandleFunc("/config/cabecalho/salvar", h.handleCabecalhoSalvar)
	mux.HandleFunc("/config/cabecalho/preview", h.handleCabecalhoPreview)
}

// empresaExemplo aparece no preview quando o servidor ainda não mandou os parâmetros.
func empresaExemplo() config.EmpresaParametros {
	return config.EmpresaParametros{
		Nome:   "Nome do Estabelecimento",
		Razao:  "Razão Social Ltda",
		CNPJ:   "00.000.000/0001-00",
		IE:     "000.000.000.000",
		Rua:    "Rua Exemplo, 123",
		Bairro: "Centro",
		Cidade: "Cidade",
		Estado: "UF",
		CEP:    "00000-000",
	}
}

func (h *ConfigHandler) empresaPreview(r *http.Request) (config.EmpresaParametros, bool) {
	if e, ok := h.cfg.GetEmpresaParametros(); ok {
		return e, true
	}
	if _, ok := h.cfg.RefreshEmpresaParametros(r.Context()); ok {
		if e, ok := h.cfg.GetEmpresaParametros(); ok {
			return e, true
		}
	}
	return empresaExemplo(), false
}

func (h *ConfigHandler) handleCabecalhoPage(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSONError(w, http.StatusMethodNotAllowed, "método não permitido")
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	io.WriteString(w, cabecalhoPageHTML)
}

func (h *ConfigHandler) handleCabecalhoDados(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSONError(w, http.StatusMethodNotAllowed, "método não permitido")
		return
	}
	e, carregada := h.empresaPreview(r)
	writeJSON(w, http.StatusOK, map[string]any{
		"cabecalho":         h.cfg.GetCabecalhoConfig(),
		"empresa":           e,
		"empresa_carregada": carregada,
	})
}

func lerCabecalho(r *http.Request) (config.CabecalhoConfig, error) {
	body, err := io.ReadAll(io.LimitReader(r.Body, 4<<20))
	if err != nil {
		return config.CabecalhoConfig{}, errorString("não foi possível ler o corpo da requisição")
	}
	defer r.Body.Close()
	var c config.CabecalhoConfig
	if err := json.Unmarshal(body, &c); err != nil {
		return config.CabecalhoConfig{}, errorString("JSON inválido: verifique a sintaxe")
	}
	return config.NormalizeCabecalhoConfig(c), nil
}

func (h *ConfigHandler) handleCabecalhoSalvar(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if r.Method != http.MethodPost {
		writeJSONError(w, http.StatusMethodNotAllowed, "método não permitido")
		return
	}
	c, err := lerCabecalho(r)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "erro": err.Error()})
		return
	}
	if c.LogoBase64 != "" {
		logo, err := cabecalho.NormalizarLogo(c.LogoBase64)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "erro": err.Error()})
			return
		}
		c.LogoBase64 = logo
	}
	if err := h.cfg.SetCabecalhoConfig(c); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "erro": err.Error()})
		return
	}
	h.logger.Printf("config: layout do cabeçalho salvo (ativo=%v logo=%v)", c.Ativo, c.LogoBase64 != "")
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "cabecalho": h.cfg.GetCabecalhoConfig()})
}

// handleCabecalhoPreview devolve o PNG do cabeçalho com a config enviada (ainda
// não salva). ?largura=58 ou 80.
func (h *ConfigHandler) handleCabecalhoPreview(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSONError(w, http.StatusMethodNotAllowed, "método não permitido")
		return
	}
	c, err := lerCabecalho(r)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}
	estreita := r.URL.Query().Get("largura") == "58"
	widthDots := cabecalho.LarguraDots(estreita)

	e, _ := h.empresaPreview(r)
	img, err := cabecalho.Render(e, c, widthDots)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}
	if img == nil {
		w.Header().Set("X-Altura-Dots", "0")
		w.Header().Set("X-Largura-Dots", strconv.Itoa(widthDots))
		w.WriteHeader(http.StatusNoContent)
		return
	}
	b, err := cabecalho.PNG(img)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Altura-Dots", strconv.Itoa(img.Bounds().Dy()))
	w.Header().Set("X-Largura-Dots", strconv.Itoa(widthDots))
	_, _ = w.Write(b)
}
