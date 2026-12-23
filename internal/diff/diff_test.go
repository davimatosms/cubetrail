package diff

import (
	"fmt"
	"math/rand/v2"
	"strings"
	"testing"
)

func render(result Result) string {
	signs := map[Kind]string{Added: "+", Removed: "-", Unchanged: " ", Skipped: "~"}
	var text strings.Builder
	for _, line := range result.Lines {
		fmt.Fprintf(&text, "%s%d%s|", signs[line.Kind], line.Number, line.Text)
	}
	return text.String()
}

func TestCompare(t *testing.T) {
	cases := map[string]struct{ before, after, want string }{
		"new file":      {"", "a\nb\n", "+1a|+2b|"},
		"middle change": {"1\n2\n3\n4\n5\n6\n7\n8\n9\n", "1\n2\n3\n4\nX\n6\n7\n8\n9\n", "~0| 22| 33| 44|-55|+5X| 66| 77| 88|~0|"},
		"insertion":     {"a\nc\n", "a\nb\nc\n", " 1a|+2b| 3c|"},
		"final newline": {"a", "a\n", "-1a|+1a|"},
		"no change":     {"a\n", "a\n", "~0|"},
	}
	for name, tc := range cases {
		if got := render(Compare(tc.before, tc.after)); got != tc.want {
			t.Errorf("%s: got %s, want %s", name, got, tc.want)
		}
	}
}

// TestCompareRebuildsBothTexts checks the property that matters: the user approves the
// diff, so it must describe the change exactly.
func TestCompareRebuildsBothTexts(t *testing.T) {
	random := rand.New(rand.NewPCG(1, 2))
	randomLines := func() []string {
		var lines []string
		for range random.IntN(12) {
			lines = append(lines, string(rune('a'+random.IntN(4)))+"\n")
		}
		return lines
	}
	for range 3000 {
		before, after := randomLines(), randomLines()
		var rebuiltBefore, rebuiltAfter strings.Builder
		for _, line := range compareLines(before, after) {
			if line.Kind != Added {
				rebuiltBefore.WriteString(line.Text + "\n")
			}
			if line.Kind != Removed {
				rebuiltAfter.WriteString(line.Text + "\n")
			}
		}
		if rebuiltBefore.String() != strings.Join(before, "") || rebuiltAfter.String() != strings.Join(after, "") {
			t.Fatalf("diff of %q and %q is wrong", before, after)
		}
	}
}

func TestHugeChangeIsStillShown(t *testing.T) {
	result := Compare(strings.Repeat("a\n", 3000), strings.Repeat("b\n", 3000))
	if result.Added != 3000 || result.Removed != 3000 || !result.Truncated || len(result.Lines) != maxShownLines {
		t.Fatalf("added=%d removed=%d shown=%d", result.Added, result.Removed, len(result.Lines))
	}
}
