package desktop

import "testing"

func TestOnlyWebPagesAreOpened(t *testing.T) {
	for _, address := range []string{"", "/etc/hosts", "file:///etc/hosts", "http://exemplo.com", "-a Calculator", "https://", "vscode://x"} {
		if err := OpenBrowser(t.Context(), address); err == nil {
			t.Errorf("%q was opened", address)
		}
	}
}
