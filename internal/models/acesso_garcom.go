package models

import (
	"errors"
	"strings"
)

// AcessoGarcomRequest imprime a comandinha de acesso do garçom
// (POST /impressao/acesso-garcom): nome, QR Code da Wi-Fi e QR Code que
// abre o sistema já logado.
type AcessoGarcomRequest struct {
	ImprimirAgora bool   `json:"imprimir_agora"`
	Driver        string `json:"driver"`
	Modelo        string `json:"modelo"` // "56mm" | "58mm" | "80mm"
	Operador      string `json:"operador,omitempty"`

	Nome    string `json:"nome"`
	Usuario string `json:"usuario,omitempty"`
	Senha   string `json:"senha,omitempty"`

	WifiNome   string `json:"wifi_nome,omitempty"`
	WifiSenha  string `json:"wifi_senha,omitempty"`
	WifiQRCode string `json:"wifi_qrcode,omitempty"` // texto "WIFI:T:WPA;S:...;P:...;;"

	LoginURL    string `json:"login_url,omitempty"`    // endereço mostrado em texto
	LoginQRCode string `json:"login_qrcode,omitempty"` // link /login?acesso=...
}

func (r *AcessoGarcomRequest) Normalize() {
	r.Driver = strings.TrimSpace(r.Driver)
	r.Modelo = strings.TrimSpace(strings.ToLower(r.Modelo))
	r.Operador = strings.TrimSpace(r.Operador)
	r.Nome = strings.TrimSpace(r.Nome)
	r.Usuario = strings.TrimSpace(r.Usuario)
	r.Senha = strings.TrimSpace(r.Senha)
	// Rede e senha da Wi-Fi podem ter espaço de propósito: não mexe no meio.
	r.WifiNome = strings.Trim(r.WifiNome, "\r\n")
	r.WifiSenha = strings.Trim(r.WifiSenha, "\r\n")
	r.WifiQRCode = strings.Trim(r.WifiQRCode, "\r\n")
	r.LoginURL = strings.TrimSpace(r.LoginURL)
	r.LoginQRCode = strings.TrimSpace(r.LoginQRCode)
}

func (r AcessoGarcomRequest) Validate() error {
	var errs []string
	if r.Nome == "" {
		errs = append(errs, `campo "nome" é obrigatório`)
	}
	if r.WifiQRCode == "" && r.LoginQRCode == "" {
		errs = append(errs, `informe "wifi_qrcode" ou "login_qrcode"`)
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
