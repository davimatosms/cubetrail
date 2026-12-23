// Package diff compares two versions of a text line by line.
package diff

import "strings"

const (
	contextLines = 3
	// maxComparedCells bounds the memory of the comparison. Larger changes are shown as
	// one block removed and one block added, which is still correct.
	maxComparedCells = 4_000_000
	maxShownLines    = 2_000
)

// Kind says what happened to a line.
type Kind string

const (
	Added     Kind = "added"
	Removed   Kind = "removed"
	Unchanged Kind = "unchanged"
	Skipped   Kind = "skipped" // Stands for unchanged lines left out.
)

// Line is one row of the comparison. Number refers to the new text, or to the old one when
// the line was removed.
type Line struct {
	Kind   Kind   `json:"kind"`
	Number int    `json:"number,omitempty"`
	Text   string `json:"text"`
}

// Result is a comparison ready to be shown.
type Result struct {
	Added     int    `json:"added"`
	Removed   int    `json:"removed"`
	Lines     []Line `json:"lines"`
	Truncated bool   `json:"truncated"`
}

// Compare returns the changed lines with some context around them.
func Compare(before, after string) Result {
	lines := compareLines(splitLines(before), splitLines(after))
	result := Result{}
	for _, line := range lines {
		switch line.Kind {
		case Added:
			result.Added++
		case Removed:
			result.Removed++
		}
	}
	result.Lines = withContext(lines)
	if len(result.Lines) > maxShownLines {
		result.Lines, result.Truncated = result.Lines[:maxShownLines], true
	}
	return result
}

// splitLines keeps the line endings, so that a change of ending shows up as a change.
func splitLines(text string) []string {
	var lines []string
	for line := range strings.Lines(text) {
		lines = append(lines, line)
	}
	return lines
}

func compareLines(before, after []string) []Line {
	prefix := 0
	for prefix < len(before) && prefix < len(after) && before[prefix] == after[prefix] {
		prefix++
	}
	suffix := 0
	for suffix < len(before)-prefix && suffix < len(after)-prefix && before[len(before)-1-suffix] == after[len(after)-1-suffix] {
		suffix++
	}
	oldMiddle, newMiddle := before[prefix:len(before)-suffix], after[prefix:len(after)-suffix]

	var lines []Line
	add := func(kind Kind, number int, text string) {
		lines = append(lines, Line{Kind: kind, Number: number, Text: strings.TrimSuffix(text, "\n")})
	}
	for index := range prefix {
		add(Unchanged, index+1, after[index])
	}
	common := commonLengths(oldMiddle, newMiddle)
	i, j := 0, 0
	for i < len(oldMiddle) || j < len(newMiddle) {
		switch {
		case i < len(oldMiddle) && j < len(newMiddle) && common != nil && oldMiddle[i] == newMiddle[j]:
			add(Unchanged, prefix+j+1, newMiddle[j])
			i, j = i+1, j+1
		case i < len(oldMiddle) && (common == nil || j == len(newMiddle) || common[i+1][j] >= common[i][j+1]):
			add(Removed, prefix+i+1, oldMiddle[i])
			i++
		default:
			add(Added, prefix+j+1, newMiddle[j])
			j++
		}
	}
	for index := len(after) - suffix; index < len(after); index++ {
		add(Unchanged, index+1, after[index])
	}
	return lines
}

// commonLengths fills the longest common subsequence table: cell [i][j] is the number of
// lines that before[i:] and after[j:] share. It returns nil when the table would be too big.
func commonLengths(before, after []string) [][]int32 {
	if (len(before)+1)*(len(after)+1) > maxComparedCells {
		return nil
	}
	table := make([][]int32, len(before)+1)
	for i := range table {
		table[i] = make([]int32, len(after)+1)
	}
	for i := len(before) - 1; i >= 0; i-- {
		for j := len(after) - 1; j >= 0; j-- {
			if before[i] == after[j] {
				table[i][j] = table[i+1][j+1] + 1
			} else {
				table[i][j] = max(table[i+1][j], table[i][j+1])
			}
		}
	}
	return table
}

// withContext replaces long unchanged stretches with a single skipped line.
func withContext(lines []Line) []Line {
	near := make([]bool, len(lines))
	for index, line := range lines {
		if line.Kind == Unchanged {
			continue
		}
		for around := max(0, index-contextLines); around <= min(len(lines)-1, index+contextLines); around++ {
			near[around] = true
		}
	}
	shown := []Line{}
	for index, line := range lines {
		if near[index] {
			shown = append(shown, line)
		} else if len(shown) == 0 || shown[len(shown)-1].Kind != Skipped {
			shown = append(shown, Line{Kind: Skipped})
		}
	}
	return shown
}
