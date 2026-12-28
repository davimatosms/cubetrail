package browser

import (
	"bytes"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"testing"

	"github.com/davimatosms/cubetrail/internal/webpage"
)

func newTestBrowser(t *testing.T, dialer *net.Dialer) *Browser {
	t.Helper()
	if _, err := findChrome(); err != nil {
		t.Skip(err)
	}
	browser := New(t.TempDir(), func(string) {})
	browser.dialer, browser.headless = dialer, true
	t.Cleanup(browser.Close)
	return browser
}

func TestBrowserReadsTypesAndClicks(t *testing.T) {
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		if name := r.URL.Query().Get("name"); name != "" {
			_, _ = io.WriteString(w, "<title>Done</title><p>Hello "+name+" from "+r.URL.Query().Get("city")+"</p>")
			return
		}
		_, _ = io.WriteString(w, `<title>Form</title><form><label>Name <input name="name" value="old"></label>
			<label>City <select name="city"><option>Rome</option><option>Oslo</option></select></label><button>Send</button><input type="password" aria-label="Key"><input type="checkbox" aria-label="Agree" checked></form><script>alert("stop")</script>`)
	}))
	t.Cleanup(site.Close)
	browser := newTestBrowser(t, &net.Dialer{})
	if _, err := browser.Read(t.Context(), "t1"); !errors.Is(err, ErrNoPage) {
		t.Fatalf("got %v", err)
	}
	address, _ := url.Parse(site.URL)
	page, err := browser.Open(t.Context(), "t1", address)
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"[1] field: Name (filled)", "[3] button: Send", "[4] password field: Key (empty)", "[5] checkbox: Agree (checked)"}; page.Title != "Form" || len(page.Elements) != 5 || page.Elements[0] != want[0] || !slices.Equal(page.Elements[2:], want[1:]) {
		t.Fatalf("got %+v", page)
	}
	find := func(number int) Element {
		element, err := browser.Find(t.Context(), "t1", number)
		if err != nil {
			t.Fatal(err)
		}
		return element
	}
	if page, err := browser.Type(t.Context(), "t1", 1, find(1), ""); err != nil || page.Elements[0] != "[1] field: Name (empty)" {
		t.Fatalf("got %+v, %v", page.Elements, err)
	}
	if page, err := browser.Type(t.Context(), "t1", 1, find(1), "Ana"); err != nil || page.Elements[0] != "[1] field: Name (filled)" {
		t.Fatalf("got %+v, %v", page.Elements, err)
	}
	if _, err := browser.Type(t.Context(), "t1", 2, find(2), "Oslo"); err != nil {
		t.Fatal(err)
	}
	if picture, err := browser.Screenshot(t.Context(), "t1"); err != nil || !bytes.HasPrefix(picture, []byte("\x89PNG")) {
		t.Fatalf("got %d bytes, %v", len(picture), err)
	}
	send := find(3)
	if _, err := browser.Click(t.Context(), "t1", 3, Element{Kind: "button", Name: "Cancel", Host: send.Host}); err == nil {
		t.Fatal("clicked something that was not approved")
	}
	page, err = browser.Click(t.Context(), "t1", 3, send)
	if err != nil || !strings.Contains(page.Text, "Hello Ana from Oslo") {
		t.Fatalf("got %+v, %v", page, err)
	}
	if _, err := browser.Find(t.Context(), "t1", 3); err == nil {
		t.Fatal("an element of the old page is still valid")
	}
	if err := browser.CloseTab(t.Context(), "t1"); err != nil {
		t.Fatal(err)
	}
}

func TestBrowserDoesNotReachTheInternalNetwork(t *testing.T) {
	var reached []string
	site := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) { reached = append(reached, r.Host) }))
	t.Cleanup(site.Close)
	browser := newTestBrowser(t, webpage.PublicDialer())
	for _, host := range []string{"127.0.0.1", "localhost"} {
		address, _ := url.Parse(strings.Replace(site.URL, "127.0.0.1", host, 1))
		_, _ = browser.Open(t.Context(), "t1", address)
	}
	if slices.Sort(reached); len(reached) > 0 {
		t.Fatalf("reached %v", reached)
	}
}
