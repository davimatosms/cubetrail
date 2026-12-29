package domain

import (
	"regexp"
	"strings"
)

const (
	secretName  = `(?:[\w-]*(?:password|passwd|passphrase|senha|chave (?:de |da )?api|chave de acesso|chave (?:secreta|privada)|secret|token|credential|api[ _-]?key|access[ _-]?key|private[ _-]?key)[\w-]*|\b(?:[\w-]*[_-])?(?:pass|pwd))`
	quotedValue = `"[^"\n]*"|'[^'\n]*'`
	assignSign  = `(?:=>|:=|[=:])`
	// "The password of the database is x", in English and in Portuguese.
	spokenSign = "[\"'`*]*(?:[ \\t]+[\\pL\\d_-]+){0,4}?(?:[ \\t]*[:=]|[ \\t]+(?:is|was|é|eh|era)(?:[ \\t]*:|[ \\t]))[ \\t`*]*"
	valueStart = quotedValue + "|[^\\s\"'`&;|*]"
)

// documentSecretPattern finds a possible key. The first group stays, and the second one is the
// key, or only its start when there is a findEnd.
type documentSecretPattern struct {
	*regexp.Regexp
	// findEnd gives the size of the value at the start of rest. It must not read much further
	// than that: the search continues from there, and a long text would take minutes.
	findEnd func(name, found, rest string) int
	// isKey is empty when everything found is a key.
	isKey func(name, value string) bool
}

var documentSecretPatterns = []documentSecretPattern{
	{Regexp: regexp.MustCompile(`(?s)()(-----BEGIN [A-Z ]*PRIVATE KEY-----.*?(?:-----END [A-Z ]*PRIVATE KEY-----|$))`)},
	{
		Regexp: regexp.MustCompile("(?i)((?:\\bauthorization[\"'`*]*[ \\t]*" + assignSign + "[ \\t\"'`*]*)?\\b(?:bearer|basic)[ \\t]+)([\\w.~+/=-]{8,})"),
		isKey:  isAuthorizationKey,
	},
	{
		Regexp:  regexp.MustCompile(`(://[^/\s:]*:)([^/\s])`),
		findEnd: findURLPasswordEnd,
		isKey:   func(_, value string) bool { return value != "" },
	},
	{
		Regexp:  regexp.MustCompile("(?i)(" + secretName + "[\"'`*]*[ \\t]*" + assignSign + "[ \\t`*]*)((?:bearer|basic) \\[hidden\\]|" + quotedValue + "|[^\\s\"'`&;|*])"),
		findEnd: findValueEnd,
		isKey:   isAssignedKey,
	},
	{
		Regexp:  regexp.MustCompile("(?i)(--" + secretName + "[ \\t]+)(" + quotedValue + "|[^\\s\"'`&;|-])"),
		findEnd: findValueEnd,
	},
	{
		Regexp:  regexp.MustCompile("(?i)(" + secretName + spokenSign + ")(" + valueStart + ")"),
		findEnd: findValueEnd,
		isKey:   isSpokenKey,
	},
	{
		// A table row: | API key | x |
		Regexp:  regexp.MustCompile("(?i)(\\|[^|\\n]*" + secretName + "[^|\\n]*\\|[ \\t`*]*)(" + valueStart + ")"),
		findEnd: findValueEnd,
		isKey:   isSpokenKey,
	},
	{Regexp: regexp.MustCompile(`()(\b(?:sk-|sk_live_|rk_live_|gh[pousr]_|github_pat_|glpat-|xox[abeprs]-|AKIA|AIza|hf_|npm_|eyJ)[\w.-]{12,})`)},
}

var (
	alreadyHidden = regexp.MustCompile(`(?i)^["']?(?:(?:bearer|basic) )?\[hidden\][^\pL\pN]*$`)
	// A space or a quote, another command (a&&b) or another parameter (a=1&b=2).
	valueEnd = regexp.MustCompile("[&;|]*(?:[\\s\"'`]|$)|(?:&&|\\|\\|)(?:[a-z][a-z-]*(?:[\\s\"'`]|$)|\\./)|[&;][A-Za-z_][\\w.%\\[\\]-]*=(?:[^=]|$)")
	// An address with a port where a password would be.
	urlPort = regexp.MustCompile(`^://(?:\[[0-9A-Fa-f:.]*\]|[^/\s:]*)(?::[0-9]{0,5})?/`)
	urlEnd  = regexp.MustCompile(`\s|://|$`)
)

// HideDocumentSecrets is HideSecrets for a text that people read: "token limit" stays. It also
// tells how many hidden keys the text has, including the ones that were already hidden.
func HideDocumentSecrets(text string) (string, int) {
	for _, pattern := range documentSecretPatterns {
		text = pattern.hide(text)
	}
	return text, strings.Count(text, hiddenSecret)
}

// hide goes through the text only once.
func (p documentSecretPattern) hide(text string) string {
	var result strings.Builder
	for {
		groups := p.FindStringSubmatchIndex(text)
		if groups == nil {
			result.WriteString(text)
			return result.String()
		}
		start, end := groups[4], groups[5]
		name := text[groups[2]:groups[3]]
		if p.findEnd != nil {
			end = start + p.findEnd(name, text[start:end], text[start:])
		}
		value := text[start:end]
		if !alreadyHidden.MatchString(value) && (p.isKey == nil || p.isKey(name, value)) {
			value = hiddenSecret
		}
		result.WriteString(text[:start])
		result.WriteString(value)
		text = text[end:] // Another parameter can also be a key.
	}
}

// findValueEnd separates a value from what follows it without a space. In doubt, it is all value.
func findValueEnd(_, found, rest string) int {
	if len(found) > 1 && (found[0] == '"' || found[0] == '\'' || strings.HasSuffix(found, hiddenSecret)) {
		return len(found)
	}
	return valueEnd.FindStringIndex(rest)[0]
}

// findURLPasswordEnd goes until the last @, because a password can have @ and /. It is zero when
// the address has no password.
func findURLPasswordEnd(name, _, rest string) int {
	rest = rest[:urlEnd.FindStringIndex(rest)[0]]
	if end := strings.LastIndex(rest, "@"); end > 0 && !urlPort.MatchString(name+rest) {
		return end
	}
	return 0
}

// isAssignedKey rejects the end of a sign, => or :=, that has no value after it.
func isAssignedKey(name, value string) bool {
	return !(strings.HasSuffix(name, "=") && value == ">") && !(strings.HasSuffix(name, ":") && value == "=")
}

// isAuthorizationKey tells a key from a common word, such as in "basic knowledge". A key mixes
// cases, digits or symbols, but after "Authorization:" everything is a key.
func isAuthorizationKey(name, value string) bool {
	if strings.HasPrefix(strings.ToLower(name), "authorization") {
		return true
	}
	value = strings.TrimRight(value, ".")
	return strings.Trim(value[min(1, len(value)):], "abcdefghijklmnopqrstuvwxyz-") != ""
}

// isSpokenKey tells a key from the common words of a sentence, such as in "the password is wrong".
// shortcut: a password with only letters stays, use a list of common words if that shows up.
func isSpokenKey(name, value string) bool {
	value = strings.Trim(value, "\"'.,:!?()")
	if len(value) < 6 || strings.Contains(value, "://") || strings.Contains(value, hiddenSecret) {
		return false
	}
	if strings.Trim(value, "0123456789.,%") == "" {
		return !strings.Contains(strings.ToLower(name), "token") // A count, such as "token limit: 200000".
	}
	return strings.ContainsAny(value, "0123456789#$%!@&+=^~")
}
