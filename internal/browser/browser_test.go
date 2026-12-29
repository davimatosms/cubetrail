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

// TestBrowserKeepsEditableContentPrivate writes "secret" wherever a person could have typed.
func TestBrowserKeepsEditableContentPrivate(t *testing.T) {
	const content = `<title>Editor</title><style>* { transition: all 1s } div { min-height: 20px } b { visibility: visible }</style><p>Before</p>
		<div EDITABLE>secret</div>
		<div EDITABLE aria-label="Note">secret</div>
		<div EDITABLE aria-label="Blank"></div>
		<div EDITABLE aria-label="Outer">secret <div EDITABLE aria-label="Inner">secret</div><a href="/secret">secret</a><span contenteditable="false">secret <button>secret</button></span></div>
		<div role="button">Open <b EDITABLE>secret</b></div>
		<label>Title <span EDITABLE>secret</span><input></label>
		<p contenteditable="false">After</p>`
	want := []string{
		"[1] field: no name (filled)", "[2] field: Note (filled)", "[3] field: Blank (empty)", "[4] field: Outer (filled)", "[5] field: no name (filled)", "[6] link: no name", "[7] button: no name",
		"[8] button: Open", "[9] field: no name (filled)", "[10] field: no name (filled)", "[11] field: Title (empty)",
	}
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = io.WriteString(w, strings.ReplaceAll(content, "EDITABLE", r.URL.Query().Get("format")))
	}))
	t.Cleanup(site.Close)
	browser := newTestBrowser(t, &net.Dialer{})
	for _, format := range []string{`contenteditable="true"`, `contenteditable`, `contenteditable=""`, `contenteditable="plaintext-only"`, `contenteditable="TRUE"`} {
		address, _ := url.Parse(site.URL + "?format=" + url.QueryEscape(format))
		if _, err := browser.Open(t.Context(), "t1", address); err != nil {
			t.Fatal(err)
		}
		// The second reading shows that the first one left the page as it was.
		for range 2 {
			page, err := browser.Read(t.Context(), "t1")
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(page.Elements, want) {
				t.Errorf("%s: got %q", format, page.Elements)
			}
			if strings.Contains(page.Text, "secret") || !strings.Contains(page.Text, "Before") || !strings.Contains(page.Text, "Open") || !strings.Contains(page.Text, "After") {
				t.Errorf("%s: got text %q", format, page.Text)
			}
		}
		if element, err := browser.Find(t.Context(), "t1", 1); err != nil || element.Name != "" {
			t.Errorf("%s: got %+v, %v", format, element, err)
		}
	}
}

// TestBrowserKeepsEditorsPrivateInAnyPage has pages that show or describe what is inside an editor in other ways.
func TestBrowserKeepsEditorsPrivateInAnyPage(t *testing.T) {
	const area = `<p>Before</p><div>Near <i>text</i><div id="a" contenteditable>x <b>secret</b></div>end</div><p>After</p>`
	const controls = `<button aria-label="secret">secret</button><button name="secret"></button><button title="secret"></button>
		<input type="button" value="secret"><input type="submit" value="secret"><input placeholder="secret"><textarea name="secret">secret</textarea>
		<a href="/secret" title="secret"><img alt="secret" width="9" height="9"></a><input type="image" alt="secret" name="secret" width="9" height="9">
		<select aria-label="secret"><option>secret</option></select>`
	inside := []string{
		"button: no name", "button: no name", "button: no name", "button: no name", "button: no name", "field: no name (empty)", "field: no name (filled)",
		"link: no name", "button: no name", "choice: no name",
	}
	editor := []string{"field: no name (filled)"}
	tests := []struct {
		name, content, text string
		elements            []string
	}{
		{"inline style", strings.Replace(area, "<b>", `<b style="visibility: visible !important">`, 1), "Before Near text end After", editor},
		{"specific rule", `<style>#a#a b { visibility: visible !important }</style>` + area, "Before Near text end After", editor},
		{"layer", `<style>@layer page { b { visibility: visible !important } }</style>` + area, "Before Near text end After", editor},
		{"what is not shown stays out", `<p hidden>gone</p><script>"gone"</script><textarea>gone</textarea><div style="visibility: hidden">gone<b style="visibility: visible">Shown</b></div>` + area, "Shown Before Near text end After", append([]string{"field: no name (filled)"}, editor...)},
		{"code for browsers without scripts", `<p>Shown</p><noscript><img src="/x">gone</noscript>` + area, "Shown Before Near text end After", editor},
		{"field outside with the name of a property", `<div contenteditable><form id="f" role="button" aria-label="secret">secret</form></div><input form="f" name="parentElement">`, "", []string{"field: no name (filled)", "button: no name", "field: parentElement (empty)"}},
		{"lines and cells", `<div>One<br>two<table><tr><td>three</td><td>four</td></tr></table><pre>five
six</pre>` + area + `</div>`, "One two three four five six Before Near text end After", editor},
		{"shadow", `<div><template shadowrootmode="open"><slot name="shown"></slot></template>gone<div slot="shown">Shown</div>` + strings.Replace(area, "<div>", `<div slot="shown">`, 1) + `</div>`, "Shown Near text end", editor},
		{"controls", `<p>Before</p><div contenteditable aria-label="Note">` + controls + `</div>`, "Before", append([]string{"field: Note (filled)"}, inside...)},
		{"design mode", `<p>secret</p>` + controls + `<div contenteditable aria-label="secret">secret</div><script>document.designMode = "on"</script>`, "", append(append([]string{"field: no name (filled)"}, inside...), "field: no name (filled)")},
		{"empty design mode", `<body style="height: 90px"><script>document.designMode = "on"</script>`, "", []string{"field: no name (empty)"}},
	}
	var content string
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = io.WriteString(w, "<!doctype html><title>Editor</title>"+content)
	}))
	t.Cleanup(site.Close)
	browser := newTestBrowser(t, &net.Dialer{})
	address, _ := url.Parse(site.URL)
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			content = test.content
			page, err := browser.Open(t.Context(), "t1", address)
			if err != nil {
				t.Fatal(err)
			}
			if text := strings.Join(strings.Fields(page.Text), " "); text != test.text {
				t.Errorf("got text %q", text)
			}
			var elements []string
			for _, line := range page.Elements {
				_, element, _ := strings.Cut(line, "] ")
				elements = append(elements, element)
			}
			if !slices.Equal(elements, test.elements) {
				t.Errorf("got %q", elements)
			}
			for index, element := range elements {
				if element != "choice: no name" {
					continue
				}
				found, err := browser.Find(t.Context(), "t1", index+1)
				if err != nil {
					t.Fatal(err)
				}
				if _, err := browser.Type(t.Context(), "t1", index+1, found, "other"); err == nil || strings.Contains(err.Error(), "secret") {
					t.Errorf("got %v", err)
				}
			}
		})
	}
}

// TestBrowserReadsFormsWithFieldsNamedLikeProperties has fields that take the place of what the form offers to scripts.
func TestBrowserReadsFormsWithFieldsNamedLikeProperties(t *testing.T) {
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		field := `<input name="` + r.URL.Query().Get("name") + `">`
		content := `<!doctype html><title>Form</title><form>Plain` + field + `</form>`
		if r.URL.Query().Has("editor") {
			content += `<form>Around` + field + `<div contenteditable>secret</div></form><form role="button">Open` + field + `</form><form contenteditable>secret` + field + `</form>`
		}
		_, _ = io.WriteString(w, content)
	}))
	t.Cleanup(site.Close)
	browser := newTestBrowser(t, &net.Dialer{})
	read := func(t *testing.T, query, text string, elements ...string) {
		address, _ := url.Parse(site.URL + "?" + query)
		page, err := browser.Open(t.Context(), "t1", address)
		if err != nil {
			t.Fatal(err)
		}
		if got := strings.Join(strings.Fields(page.Text), " "); got != text {
			t.Errorf("got text %q", got)
		}
		if !slices.Equal(page.Elements, elements) {
			t.Errorf("got %q", page.Elements)
		}
	}
	t.Run("without editor", func(t *testing.T) {
		read(t, "name=closest", "Plain", "[1] field: closest (empty)")
	})
	for _, name := range []string{"closest", "matches", "querySelector", "innerText", "childNodes", "nodeType", "checkVisibility", "parentElement", "getBoundingClientRect", "getAttribute", "title", "name", "placeholder"} {
		t.Run(name, func(t *testing.T) {
			field := "field: " + name + " (empty)"
			read(t, "editor&name="+name, "Plain Around Open", "[1] "+field, "[2] "+field, "[3] field: no name (filled)", "[4] button: Open", "[5] "+field, "[6] field: no name (filled)", "[7] field: no name (empty)")
		})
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

// TestBrowserKeepsUnusualEditorsPrivate has areas that take text without being a field or having contenteditable.
func TestBrowserKeepsUnusualEditorsPrivate(t *testing.T) {
	tests := []struct{ name, area, field string }{
		{"style", `<div style="-webkit-user-modify: read-write">x <b>secret</b></div>`, "field: no name (filled)"},
		{"style of the page", `<style>.note { -webkit-user-modify: read-write-plaintext-only }</style><div class="note" aria-label="Note">secret</div>`, "field: Note (filled)"},
		{"role", `<div role="textbox" aria-label="Note" tabindex="0">secret</div>`, "field: Note (filled)"},
		{"empty role", `<div role="searchbox" aria-label="Find" tabindex="0" style="height: 9px"></div>`, "field: Find (empty)"},
		{"edit context", `<canvas id="c" width="9" height="9"></canvas><script>c.editContext = new EditContext({ text: "secret" })</script>`, "field: no name (filled)"},
		{"code editor", `<div class="monaco-editor"><div>1</div><div class="view-lines">secret</div></div>`, "field: no name (filled)"},
		{"empty code editor", `<div class="monaco-editor"><div>1</div><div class="view-lines">&nbsp;</div></div>`, "field: no name (empty)"},
	}
	var content string
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = io.WriteString(w, "<!doctype html><title>Editor</title><p>Before</p><div>Near "+content+" end</div><p>After</p>")
	}))
	t.Cleanup(site.Close)
	browser := newTestBrowser(t, &net.Dialer{})
	address, _ := url.Parse(site.URL)
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			content = test.area
			page, err := browser.Open(t.Context(), "t1", address)
			if err != nil {
				t.Fatal(err)
			}
			if text := strings.Join(strings.Fields(page.Text), " "); text != "Before Near end After" {
				t.Errorf("got text %q", text)
			}
			if !slices.Equal(page.Elements, []string{"[1] " + test.field}) {
				t.Errorf("got %q", page.Elements)
			}
		})
	}
	t.Run("code sample", func(t *testing.T) {
		content = `<div class="CodeMirror"><textarea readonly style="display: none"></textarea>sample</div>`
		if page, err := browser.Open(t.Context(), "t1", address); err != nil || !strings.Contains(page.Text, "sample") {
			t.Errorf("got %q, %v", page.Text, err)
		}
	})
}

func TestBrowserTypesOnlyInTheApprovedField(t *testing.T) {
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = io.WriteString(w, `<!doctype html><title>Form</title><input aria-label="Other" autofocus><div role="textbox" aria-label="Drawn">x</div>
			<div class="CodeMirror"><textarea aria-label="Inner"></textarea><div class="CodeMirror-line">&#8203;</div></div><div style="-webkit-user-modify: read-write; height: 9px" aria-label="Styled"></div>`)
	}))
	t.Cleanup(site.Close)
	browser := newTestBrowser(t, &net.Dialer{})
	address, _ := url.Parse(site.URL)
	page, err := browser.Open(t.Context(), "t1", address)
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"[1] field: Other (empty)", "[2] field: Drawn (filled)", "[3] field: no name (empty)", "[4] field: no name (empty)", "[5] field: Styled (empty)"}; !slices.Equal(page.Elements, want) {
		t.Fatalf("got %q", page.Elements)
	}
	write := func(number int) (Page, error) {
		element, err := browser.Find(t.Context(), "t1", number)
		if err != nil {
			t.Fatal(err)
		}
		return browser.Type(t.Context(), "t1", number, element, "text")
	}
	if _, err := write(1); err != nil {
		t.Fatal(err)
	}
	if _, err := browser.Type(t.Context(), "t1", 1, Element{Kind: "field", Name: "Other", Host: address.Hostname()}, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := write(2); err == nil {
		t.Error("typed in a field that does not take the focus")
	}
	if page, err := write(3); err != nil || page.Elements[0] != "[1] field: Other (empty)" || page.Elements[3] != "[4] field: no name (filled)" {
		t.Errorf("got %q, %v", page.Elements, err)
	}
	if page, err := write(5); err != nil || page.Elements[4] != "[5] field: Styled (filled)" {
		t.Errorf("got %q, %v", page.Elements, err)
	}
}

// TestBrowserReadsLinksInsidePictures has links of SVG, which keep the address in another way than those of HTML.
func TestBrowserReadsLinksInsidePictures(t *testing.T) {
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = io.WriteString(w, `<!doctype html><title>Map</title><p>Before</p>
			<svg width="300" height="200" xmlns:xlink="http://www.w3.org/1999/xlink">
				<a href="/north?a=1"><text x="5" y="20">North</text></a>
				<a xlink:href="south"><title>South</title><rect y="30" width="20" height="20"/></a>
				<a href="http://["><text x="5" y="70">Broken</text></a>
				<text x="5" y="90" contenteditable="true">secret</text>
				<foreignObject x="5" y="100" width="90" height="40"><div contenteditable="true" aria-label="Note">secret</div></foreignObject>
				<text x="5" y="170">Legend</text>
			</svg><p>After</p><a href="/end">End</a>`)
	}))
	t.Cleanup(site.Close)
	browser := newTestBrowser(t, &net.Dialer{})
	address, _ := url.Parse(site.URL + "/maps/city")
	page, err := browser.Open(t.Context(), "t1", address)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"[1] link: North (" + site.URL + "/north?a=1)", "[2] link: South (" + site.URL + "/maps/south)", "[3] link: Broken (http://[)",
		"[4] field: no name (filled)", "[5] field: Note (filled)", "[6] link: End (" + site.URL + "/end)",
	}
	if !slices.Equal(page.Elements, want) {
		t.Errorf("got %q", page.Elements)
	}
	text := strings.Join(strings.Fields(page.Text), " ")
	for _, part := range []string{"Before", "North", "Legend", "After", "End"} {
		if !strings.Contains(text, part) {
			t.Errorf("%q is missing in %q", part, text)
		}
	}
	if strings.Contains(text, "secret") {
		t.Errorf("got what is in the editors: %q", text)
	}
	link, err := browser.Find(t.Context(), "t1", 1)
	if err != nil {
		t.Fatal(err)
	}
	if page, err = browser.Click(t.Context(), "t1", 1, link); err != nil || page.URL != site.URL+"/north?a=1" {
		t.Errorf("got %q, %v", page.URL, err)
	}
}

// TestBrowserUsesFormsWithFieldsNamedLikeProperties clicks and types when the form itself is the button or the editor.
func TestBrowserUsesFormsWithFieldsNamedLikeProperties(t *testing.T) {
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		field := `<input type="hidden" name="` + r.URL.Query().Get("name") + `">`
		_, _ = io.WriteString(w, `<!doctype html><title>Form</title><form role="button" onclick="document.title = 'Clicked'">Open`+field+`</form>
			<form contenteditable aria-label="Note" style="height: 20px">`+field+`</form>
			<button style="position: absolute; top: 300px; left: 0; width: 90px; height: 30px">Under</button>
			<form style="position: absolute; top: 300px; left: 0; width: 90px; height: 30px; background: red">`+field+`</form>`)
	}))
	t.Cleanup(site.Close)
	browser := newTestBrowser(t, &net.Dialer{})
	for _, name := range []string{"plain", "isConnected", "scrollIntoView", "getBoundingClientRect", "contains", "focus", "select", "labels", "value"} {
		t.Run(name, func(t *testing.T) {
			address, _ := url.Parse(site.URL + "?name=" + name)
			page, err := browser.Open(t.Context(), "t1", address)
			if err != nil {
				t.Fatal(err)
			}
			if want := []string{"[1] button: Open", "[2] field: Note (empty)", "[3] button: Under"}; !slices.Equal(page.Elements, want) {
				t.Fatalf("got %q", page.Elements)
			}
			find := func(number int) Element {
				element, err := browser.Find(t.Context(), "t1", number)
				if err != nil {
					t.Fatal(err)
				}
				return element
			}
			if _, err := browser.Click(t.Context(), "t1", 3, find(3)); err == nil || !strings.Contains(err.Error(), "covers this element") {
				t.Errorf("clicking under a form gave %v", err)
			}
			if page, err := browser.Click(t.Context(), "t1", 1, find(1)); err != nil || page.Title != "Clicked" {
				t.Errorf("clicking gave %q, %v", page.Title, err)
			}
			if page, err := browser.Type(t.Context(), "t1", 2, find(2), "text"); err != nil || page.Elements[1] != "[2] field: Note (filled)" {
				t.Errorf("typing gave %q, %v", page.Elements, err)
			}
		})
	}
}

// TestBrowserReadsAreasThatAreNotDrawn has closed areas, which nobody sees, and areas that are drawn only when the user gets to them.
func TestBrowserReadsAreasThatAreNotDrawn(t *testing.T) {
	const editor = `<div contenteditable aria-label="Note">secret</div>`
	const inside = `direct<p>paragraph</p><span style="display: contents">contents</span>`
	const far = `<div style="height: 9000px"></div><div style="content-visibility: auto">`
	tests := []struct {
		name, content, text string
		elements            []string
	}{
		{"closed details", `<details>` + inside + `<summary>Summary</summary><button>Go <b contenteditable>secret</b></button>` + editor + `</details>`, "Before Summary After", []string{"[1] button: no name", "[2] field: no name (filled)", "[3] field: Note (filled)"}},
		{"open details", `<details open><summary>Summary</summary>` + inside + editor + `</details>`, "Before Summary direct paragraph contents After", []string{"[1] field: Note (filled)"}},
		{"hidden", `<div style="content-visibility: hidden">` + inside + editor + `</div>`, "Before After", []string{"[1] field: Note (filled)"}},
		{"until found", `<div hidden="until-found">` + inside + editor + `</div>`, "Before After", []string{"[1] field: Note (filled)"}},
		{"empty in a closed area", `<details><summary>Summary</summary><div contenteditable aria-label="Note" style="height: 9px"> <br></div></details>`, "Before Summary After", []string{"[1] field: Note (empty)"}},
		{"far", far + inside + ` <button>Go</button></div>`, "Before direct paragraph contents Go After", []string{"[1] button: Go"}},
		{"far with an editor", far + inside + editor + `<details><summary>Summary</summary>closed</details></div>`, "Before direct paragraph contents Summary After", []string{"[1] field: Note (filled)"}},
	}
	var content string
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = io.WriteString(w, "<!doctype html><title>Areas</title><p>Before</p>"+content+"<p>After</p>")
	}))
	t.Cleanup(site.Close)
	browser := newTestBrowser(t, &net.Dialer{})
	address, _ := url.Parse(site.URL)
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			content = test.content
			page, err := browser.Open(t.Context(), "t1", address)
			if err != nil {
				t.Fatal(err)
			}
			if text := strings.Join(strings.Fields(page.Text), " "); text != test.text {
				t.Errorf("got text %q", text)
			}
			if !slices.Equal(page.Elements, test.elements) {
				t.Errorf("got %q", page.Elements)
			}
		})
	}
}
