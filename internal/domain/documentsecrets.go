package domain

import (
	"regexp"
	"strings"
)

const (
	secretName = `(?:[\w-]*(?:password|passwd|senha|secret|token|credential|api[ _-]?key|access[ _-]?key|private[ _-]?key)[\w-]*|\b(?:[\w-]*[_-])?(?:pass|pwd))`
	// The value goes until the next space, and splitValue finds where it really ends.
	quotedValue = `"[^"\n]*"|'[^'\n]*'`
	valueRest   = "[^\\s\"'`]*"
)

// In each pattern, the first group stays and the second one is the possible key.
var documentSecretPatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?s)()(-----BEGIN [A-Z ]*PRIVATE KEY-----.*?(?:-----END [A-Z ]*PRIVATE KEY-----|$))`),
	regexp.MustCompile(`(?i)(\b(?:bearer|basic)[ \t]+)([\w.~+/=-]{8,})`),
	regexp.MustCompile(`(://[^/\s:]*:)([^/\s]+)@`),
	regexp.MustCompile("(?i)(" + secretName + "[\"'`*]*[ \\t]*[=:][ \\t`*]*)((?:bearer|basic) \\[hidden\\]|" + quotedValue + "|[^\\s\"'`&;|*]" + valueRest + ")"),
	regexp.MustCompile("(?i)(--" + secretName + "[ \\t]+)(" + quotedValue + "|[^\\s\"'`&;|-]" + valueRest + ")"),
	regexp.MustCompile(`()(\b(?:sk-|sk_live_|rk_live_|gh[pousr]_|github_pat_|glpat-|xox[abeprs]-|AKIA|AIza|hf_|npm_|eyJ)[\w.-]{12,})`),
}

const (
	// authorizationPattern is the one that also finds common words, such as "basic knowledge".
	authorizationPattern = 1
	// The values of these patterns can be followed by a command or by another parameter.
	assignmentPattern = 3
	flagPattern       = 4
)

var (
	alreadyHidden = regexp.MustCompile(`(?i)^["']?(?:(?:bearer|basic) )?\[hidden\][^\pL\pN]*$`)
	// The end of a line, another command (a&&b) or another parameter (a=1&b=2).
	valueEnd = regexp.MustCompile(`[&;|]+$|(?:&&|\|\|)(?:[a-z][a-z-]*$|\./)|[&;][A-Za-z_][\w.%\[\]-]*=(?:[^=]|$)`)
)

// HideDocumentSecrets is HideSecrets for a text that people read: "token limit" stays. It also
// tells how many hidden keys the text has, including the ones that were already hidden.
func HideDocumentSecrets(text string) (string, int) {
	for index := range documentSecretPatterns {
		text = hidePattern(text, index)
	}
	return text, strings.Count(text, hiddenSecret)
}

func hidePattern(text string, index int) string {
	pattern := documentSecretPatterns[index]
	return pattern.ReplaceAllStringFunc(text, func(found string) string {
		parts := pattern.FindStringSubmatch(found)
		name, value := parts[1], parts[2]
		after := found[len(name)+len(value):]
		if index == assignmentPattern || index == flagPattern {
			value, after = splitValue(value)
			after = hidePattern(after, index) // Another parameter can also be a key.
		}
		if !alreadyHidden.MatchString(value) && (index != authorizationPattern || !isPlainWord(value)) {
			value = hiddenSecret
		}
		return name + value + after
	})
}

// splitValue separates a value from what follows it without a space. In doubt, it is all value.
func splitValue(text string) (value, after string) {
	if strings.HasPrefix(text, `"`) || strings.HasPrefix(text, "'") {
		return text, ""
	}
	if end := valueEnd.FindStringIndex(text); end != nil {
		return text[:end[0]], text[end[0]:]
	}
	return text, ""
}

// isPlainWord tells a word of a sentence from a key, which mixes cases, digits or symbols.
func isPlainWord(text string) bool {
	text = strings.TrimRight(text, ".")
	return strings.Trim(text[min(1, len(text)):], "abcdefghijklmnopqrstuvwxyz-") == ""
}
