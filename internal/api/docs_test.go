package api

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestGuideCoversTheContract finds what the code offers and the guide does not mention.
func TestGuideCoversTheContract(t *testing.T) {
	guide, err := os.ReadFile("../../docs/API.md")
	if err != nil {
		t.Fatal(err)
	}
	sources, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	patterns := map[string]*regexp.Regexp{
		"route":   regexp.MustCompile(`(?:handle|HandleFunc)\("([A-Z]+ /api/[^"]*)"`),
		"event":   regexp.MustCompile(`Type = "([a-z]+\.[a-z]+)"`),
		"command": regexp.MustCompile(`"([a-z]+\.[a-z]+)": +server\.`),
		"error":   regexp.MustCompile(`Code: "([a-z_]+)"`),
	}
	found := map[string]int{}
	for _, source := range append(sources, "../events/events.go") {
		if strings.HasSuffix(source, "_test.go") {
			continue
		}
		code, err := os.ReadFile(source)
		if err != nil {
			t.Fatal(err)
		}
		for kind, pattern := range patterns {
			for _, match := range pattern.FindAllStringSubmatch(string(code), -1) {
				found[kind]++
				// The routes of the identity files end in a variable.
				if name := match[1]; !strings.Contains(string(guide), "`"+strings.TrimSuffix(name, "/")) {
					t.Errorf("%s missing in docs/API.md: %s", kind, name)
				}
			}
		}
	}
	for kind := range patterns {
		if found[kind] == 0 {
			t.Errorf("no %s found: the pattern of this test is outdated", kind)
		}
	}
}
