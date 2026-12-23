package models

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

// Complexity chooses between the two default models of the settings.
type Complexity int

const (
	Complex Complexity = iota // The zero value, so that a doubt never weakens an answer.
	Simple
)

const maxSimpleLength = 160

// workStems begin the words that ask for work, in Portuguese and English, without accents.
var workStems = []string{
	"adicion", "ajust", "alter", "analis", "apag", "arrum", "atualiz", "commit", "compar", "conserta", "corrig", "corrij", "cri", "delet",
	"deploy", "depur", "desenh", "desenvolv", "escrev", "execut", "expli", "faca", "faz", "gere", "gerar", "implement", "instal", "investig", "melhor", "migr", "mud",
	"otimiz", "planej", "public", "refator", "remov", "renome", "resolv", "revis", "rod", "substitu", "test", "troc",
	"add", "build", "change", "create", "debug", "delete", "explain", "fix", "improve", "install", "make", "move", "plan", "refactor", "remove", "rename", "review", "run", "update", "write",
}

// ClassifyRequest follows a fixed rule instead of asking a model: a request is simple when
// it is one short line, ends with a question mark and has no word that asks for work.
func ClassifyRequest(text string) Complexity {
	text = strings.TrimSpace(text)
	if utf8.RuneCountInString(text) > maxSimpleLength || !strings.HasSuffix(text, "?") || strings.ContainsAny(text, "\n`") {
		return Complex
	}
	words := strings.FieldsFunc(withoutAccents(strings.ToLower(text)), func(r rune) bool { return !unicode.IsLetter(r) })
	for _, word := range words {
		for _, stem := range workStems {
			if strings.HasPrefix(word, stem) {
				return Complex
			}
		}
	}
	return Simple
}

func withoutAccents(text string) string {
	return strings.Map(func(r rune) rune {
		if unicode.Is(unicode.Mn, r) {
			return -1
		}
		return r
	}, norm.NFD.String(text))
}
