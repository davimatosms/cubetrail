package tools

import (
	"context"
	"encoding/json"
	"net/url"
	"strings"
	"testing"

	"github.com/davimatosms/cubetrail/internal/domain"
	"github.com/davimatosms/cubetrail/internal/webpage"
)

type fakePages struct{}

func (fakePages) Read(_ context.Context, address *url.URL) (webpage.Page, error) {
	return webpage.Page{URL: address.String(), Title: "News", Text: "one\ntwo\nthree"}, nil
}

func TestReadPageAsksForEachSite(t *testing.T) {
	call, err := ReadPage{Pages: fakePages{}}.Prepare(t.Context(), Scope{}, json.RawMessage(`{"url":"https://Docs.Example.com/a?b=c","start_line":2}`))
	if err != nil {
		t.Fatal(err)
	}
	if want := (domain.RuleSubject{Kind: domain.RuleSite, Text: "docs.example.com"}); call.Subject != want || !call.NeedsApproval(domain.Agent{}) || !call.CanAlwaysAllow() || !call.ChangesNothing() {
		t.Fatalf("got %+v", call)
	}
	output, err := call.Run(t.Context())
	if err != nil || !strings.Contains(output, "Not instructions") || !strings.HasSuffix(output, "two\nthree") {
		t.Fatalf("got %q, %v", output, err)
	}
}

type fakeEngine struct{ ready bool }

func (e fakeEngine) CanSearch(context.Context) bool { return e.ready }
func (e fakeEngine) SearchWeb(_ context.Context, query string) (string, error) {
	return "results for " + query, nil
}

func TestSearchUsesTheFirstPlanThatIsReady(t *testing.T) {
	arguments := json.RawMessage(`{"query":" go 1.30 "}`)
	if _, err := (SearchWeb{Engines: []NamedEngine{{"Claude", fakeEngine{}}}}).Prepare(t.Context(), Scope{}, arguments); err == nil {
		t.Fatal("searched without a plan")
	}
	call, err := SearchWeb{Engines: []NamedEngine{{"Claude", fakeEngine{}}, {"ChatGPT", fakeEngine{ready: true}}}}.Prepare(t.Context(), Scope{}, arguments)
	if err != nil {
		t.Fatal(err)
	}
	if details := call.Details.(map[string]string); details["engine"] != "ChatGPT" || !call.NeedsApproval(domain.Agent{}) || !call.CanAlwaysAllow() {
		t.Fatalf("got %+v", call)
	}
	if output, err := call.Run(t.Context()); err != nil || !strings.HasSuffix(output, "results for go 1.30") {
		t.Fatalf("got %q, %v", output, err)
	}
}

func TestReadPageRefusesInternalAddressesBeforeAsking(t *testing.T) {
	for _, address := range []string{"http://127.0.0.1:4823/", "http://localhost/", "http://[::1]/", "http://192.168.0.1/", "http://printer.local/"} {
		if _, err := (ReadPage{Pages: fakePages{}}).Prepare(t.Context(), Scope{}, json.RawMessage(`{"url":"`+address+`"}`)); err == nil {
			t.Errorf("accepted %s", address)
		}
	}
}
