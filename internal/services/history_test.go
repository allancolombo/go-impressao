package services

import (
	"testing"

	"github.com/goopedir/go-impressao/internal/models"
)

func TestBuildResumo(t *testing.T) {
	req := models.ImpressaoCozinhaRequest{
		Produtos: []models.Produto{
			{Nome: "X Salada", Quantidade: 2},
			{Nome: "Coca", Quantidade: 1},
			{Nome: "Batata", Quantidade: 1},
			{Nome: "Doce", Quantidade: 1},
		},
	}

	got := BuildResumo(req)
	if got != "2Un X Salada, Coca, Batata, …" {
		t.Fatalf("resumo inesperado: %q", got)
	}
}

func TestParseCursor(t *testing.T) {
	if n, err := ParseCursor(""); err != nil || n != 0 {
		t.Fatalf("esperava 0,nil: %d,%v", n, err)
	}
	if _, err := ParseCursor("-1"); err == nil {
		t.Fatalf("esperava erro")
	}
	if _, err := ParseCursor("x"); err == nil {
		t.Fatalf("esperava erro")
	}
}

func TestHasPrintedUUID(t *testing.T) {
	s := &HistoryStore{records: []HistoryRecord{
		{Status: StatusErro, Canal: "sangria", Payload: models.ImpressaoCozinhaRequest{UUID: "falhou"}},
		{Status: StatusImpresso, Canal: "sangria", Payload: models.ImpressaoCozinhaRequest{UUID: "abc-123"}},
	}}
	if !s.HasPrintedUUID("sangria", "ABC-123") {
		t.Fatalf("esperava encontrar o uuid impresso")
	}
	if s.HasPrintedUUID("sangria", "falhou") {
		t.Fatalf("impressão com erro não conta como impressa")
	}
	if s.HasPrintedUUID("caixa", "abc-123") {
		t.Fatalf("uuid de outro canal não conta")
	}
	if s.HasPrintedUUID("sangria", "") {
		t.Fatalf("uuid vazio nunca conta")
	}
}
