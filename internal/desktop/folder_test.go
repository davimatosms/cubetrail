package desktop

import "testing"

func TestCleanChosenFolder(t *testing.T) {
	for output, want := range map[string]string{"/Users/ana/meu projeto/\n": "/Users/ana/meu projeto", "/\n": "/", "\n": "", " /com espaço \n": " /com espaço "} {
		if got := cleanChosenFolder(output); got != want {
			t.Errorf("%q: got %q, want %q", output, got, want)
		}
	}
}
