package domain

import (
	"regexp"
	"strings"
)

const secretName = `[\w-]*(?:password|passwd|senha|secret|token|credential|api[ _-]?key|access[ _-]?key|private[ _-]?key)[\w-]*`

// In each pattern, the first group stays and the second one is the possible key.
var documentSecretPatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?s)()(-----BEGIN [A-Z ]*PRIVATE KEY-----.*?(?:-----END [A-Z ]*PRIVATE KEY-----|$))`),
	regexp.MustCompile(`(?i)(\b(?:bearer|basic)[ \t]+)([\w.~+/=-]{8,})`),
	regexp.MustCompile(`(://[^/\s:@]*:)([^/\s@]+)@`),
	regexp.MustCompile("(?i)(" + secretName + "[\"'`*]*[ \\t]*[=:][ \\t`*]*)((?:bearer|basic) \\[hidden\\]|\"[^\"\\n]*\"|'[^'\\n]*'|[^\\s\"'`&;|*][^\\s\"'`&;|]*)"),
	regexp.MustCompile("(?i)(--" + secretName + "[ \\t]+)(\"[^\"\\n]*\"|'[^'\\n]*'|[^\\s\"'`&;|-][^\\s\"'`&;|]*)"),
	regexp.MustCompile(`()(\b(?:sk-|sk_live_|rk_live_|gh[pousr]_|github_pat_|glpat-|xox[abeprs]-|AKIA|AIza|hf_|npm_|eyJ)[\w.-]{12,})`),
}

// authorizationPattern is the one that also finds common words, such as "basic knowledge".
const authorizationPattern = 1

// HideDocumentSecrets is HideSecrets for a text that people read: "token limit" stays. It also
// tells how many hidden keys the text has, including the ones that were already hidden.
func HideDocumentSecrets(text string) (string, int) {
	for index, pattern := range documentSecretPatterns {
		text = pattern.ReplaceAllStringFunc(text, func(found string) string {
			parts := pattern.FindStringSubmatch(found)
			if strings.Contains(parts[2], hiddenSecret) || index == authorizationPattern && isPlainWord(parts[2]) {
				return found
			}
			return parts[1] + hiddenSecret + found[len(parts[1])+len(parts[2]):]
		})
	}
	return text, strings.Count(text, hiddenSecret)
}

// isPlainWord tells a word of a sentence from a key, which mixes cases, digits or symbols.
func isPlainWord(text string) bool {
	text = strings.TrimRight(text, ".")
	return strings.Trim(text[min(1, len(text)):], "abcdefghijklmnopqrstuvwxyz-") == ""
}
