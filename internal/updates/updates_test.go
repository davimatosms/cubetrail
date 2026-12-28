package updates

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestIsNewer(t *testing.T) {
	for _, test := range []struct {
		candidate, current string
		want               bool
	}{
		{"0.2.0", "0.1.9", true}, {"0.10.0", "0.9.0", true}, {"1.0.0", "0.99.99", true},
		{"0.1.0", "0.1.0", false}, {"0.1.0", "0.2.0", false}, {"0.3.0-beta", "0.2.0", false}, {"", "0.1.0", false}, {"0.2", "0.1.0", false},
	} {
		if got := isNewer(test.candidate, test.current); got != test.want {
			t.Errorf("isNewer(%q, %q) = %v", test.candidate, test.current, got)
		}
	}
}

func TestCheckerAsksOnceADay(t *testing.T) {
	calls, status, answer := 0, http.StatusOK, `{"version":"0.2.0"}`
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls++
		w.WriteHeader(status)
		_, _ = w.Write([]byte(answer))
	}))
	defer server.Close()
	check := func(current string) (*Release, error, *Checker) {
		checker := NewChecker(current)
		checker.address = server.URL
		release, err := checker.Newer(t.Context())
		return release, err, checker
	}

	release, err, checker := check("0.1.0")
	if err != nil || release == nil || release.Version != "0.2.0" || release.URL != downloadPage {
		t.Fatalf("release=%+v err=%v", release, err)
	}
	if again, err := checker.Newer(t.Context()); err != nil || again == nil || calls != 1 {
		t.Fatalf("again=%+v calls=%d err=%v", again, calls, err)
	}
	if release, err, _ := check("0.2.0"); err != nil || release != nil {
		t.Fatalf("same version: %+v, %v", release, err)
	}
	if release, err, _ := check(""); err != nil || release != nil || calls != 2 {
		t.Fatalf("source build: %+v, %v, calls=%d", release, err, calls)
	}
	answer = `{"version":"9.0.0","url":"https://attacker.example/x"}`
	if release, err, _ := check("0.1.0"); err != nil || release == nil || release.URL != downloadPage {
		t.Fatalf("used the address of the answer: %+v, %v", release, err)
	}
	for _, broken := range []string{`{}`, `{"version":null}`, `{"version":"<b>9</b>"}`, `not json`} {
		answer = broken
		if release, _, _ := check("0.1.0"); release != nil {
			t.Fatalf("accepted %s: %+v", broken, release)
		}
	}
	status = http.StatusNotFound
	if release, err, _ := check("0.1.0"); err == nil || release != nil {
		t.Fatalf("missing file: %+v, %v", release, err)
	}
}

func TestCheckerTriesAgainSoonAfterAFailure(t *testing.T) {
	calls, status := 0, http.StatusBadGateway
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls++
		w.WriteHeader(status)
		_, _ = w.Write([]byte(`{"version":"0.2.0"}`))
	}))
	defer server.Close()
	checker := NewChecker("0.1.0")
	checker.address = server.URL

	if release, err := checker.Newer(t.Context()); err == nil || release != nil {
		t.Fatalf("release=%+v err=%v", release, err)
	}
	if _, err := checker.Newer(t.Context()); err != nil || calls != 1 {
		t.Fatalf("did not wait: calls=%d err=%v", calls, err)
	}
	if wait := time.Until(checker.nextCheck); wait > retryInterval {
		t.Fatalf("waits %v after a failure", wait)
	}
	status, checker.nextCheck = http.StatusOK, time.Time{}
	if release, err := checker.Newer(t.Context()); err != nil || release == nil {
		t.Fatalf("release=%+v err=%v", release, err)
	}
	status, checker.nextCheck = http.StatusBadGateway, time.Time{}
	if release, err := checker.Newer(t.Context()); err == nil || release == nil {
		t.Fatalf("forgot the known release: %+v, %v", release, err)
	}
}
