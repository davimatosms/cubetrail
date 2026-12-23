package models

import (
	"strings"
	"testing"

	"github.com/davimatosms/cubetrail/internal/domain"
)

func TestClassifyRequest(t *testing.T) {
	for text, want := range map[string]Complexity{
		"Qual a porta do servidor?": Simple,
		" O que é WAL? ":            Simple,
		"What is the default port?": Simple,
		"Qual a porta do servidor":  Complex,
		"Pode refatorar o login?":   Complex,
		"Você corrige o erro?":      Complex,
		"Faça os testes?":           Complex,
		"Can you fix it?":           Complex,
		"O que faz `main`?":         Complex,
		"Oi\ntudo bem?":             Complex,
		"":                          Complex,
		strings.Repeat("a", maxSimpleLength) + " é ok?": Complex,
	} {
		if got := ClassifyRequest(text); got != want {
			t.Errorf("%q: got %v", text, got)
		}
	}
}

func TestDefaultModelFollowsComplexity(t *testing.T) {
	cheap, best := domain.ModelChoice{Provider: "ollama", Model: "barato"}, domain.ModelChoice{Provider: "ollama", Model: "melhor"}
	for _, test := range []struct {
		settings   domain.Settings
		agent      domain.Agent
		complexity Complexity
		want       string
	}{
		{domain.Settings{SimpleModel: cheap, ComplexModel: best}, domain.Agent{}, Simple, "barato"},
		{domain.Settings{SimpleModel: cheap, ComplexModel: best}, domain.Agent{}, Complex, "melhor"},
		{domain.Settings{SimpleModel: cheap}, domain.Agent{}, Complex, "barato"},
		{domain.Settings{ComplexModel: best}, domain.Agent{}, Simple, "melhor"},
		{domain.Settings{SimpleModel: cheap, ComplexModel: best}, domain.Agent{Provider: "ollama", Model: "proprio"}, Simple, "proprio"},
	} {
		resolver, _ := newTestResolver("", test.settings)
		selection, err := resolver.Resolve(t.Context(), test.agent, test.complexity)
		if err != nil || selection.Model != test.want {
			t.Errorf("want %s, got %s, %v", test.want, selection.Model, err)
		}
	}
}
