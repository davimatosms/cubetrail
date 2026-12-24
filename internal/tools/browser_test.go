package tools

import (
	"context"
	"encoding/json"
	"net/url"
	"slices"
	"strings"
	"testing"

	"github.com/davimatosms/cubetrail/internal/browser"
	"github.com/davimatosms/cubetrail/internal/domain"
)

type fakeWindow struct{ done []string }

func (w *fakeWindow) Open(_ context.Context, _ string, address *url.URL) (browser.Page, error) {
	return browser.Page{URL: address.String()}, nil
}
func (w *fakeWindow) Read(context.Context, string) (browser.Page, error) { return browser.Page{}, nil }
func (w *fakeWindow) Find(_ context.Context, _ string, number int) (browser.Element, error) {
	return []browser.Element{{Kind: "field", Name: "Email", Host: "a.com"}, {Kind: "password field", Name: "Password", Host: "a.com"}, {Kind: "button", Name: "Send", Host: "a.com"}}[number-1], nil
}
func (w *fakeWindow) Click(_ context.Context, _ string, _ int, approved browser.Element) (browser.Page, error) {
	w.done = append(w.done, "click "+approved.Name)
	return browser.Page{}, nil
}
func (w *fakeWindow) Type(_ context.Context, _ string, _ int, approved browser.Element, text string) (browser.Page, error) {
	w.done = append(w.done, approved.Name+"="+text)
	return browser.Page{}, nil
}
func (w *fakeWindow) Screenshot(context.Context, string) ([]byte, error) { return []byte("png"), nil }
func (w *fakeWindow) Show(context.Context, string) error {
	w.done = append(w.done, "show")
	return nil
}

func TestBrowserToolsAskBeforeActing(t *testing.T) {
	window := &fakeWindow{}
	allowed := domain.Agent{}
	for _, test := range []struct {
		tool      Tool
		arguments string
		reads     bool
	}{
		{OpenInBrowser{window}, `{"url":"https://a.com/x"}`, true},
		{ClickInBrowser{window}, `{"element":3}`, false},
		{TypeInBrowser{window}, `{"fields":[{"element":1,"text":"ana@a.com"}]}`, false},
	} {
		call, err := test.tool.Prepare(t.Context(), Scope{}, json.RawMessage(test.arguments))
		if err != nil {
			t.Fatal(err)
		}
		if !call.NeedsApproval(allowed) || call.ChangesNothing() != test.reads || call.CanAlwaysAllow() != test.reads {
			t.Errorf("%s: got %+v", test.tool.Spec().Name, call)
		}
		if _, err := call.Run(t.Context()); err != nil {
			t.Error(err)
		}
	}
	if want := []string{"click Send", "Email=ana@a.com"}; !slices.Equal(window.done, want) {
		t.Fatalf("got %q", window.done)
	}
}

func TestBrowserLeavesSecretsToTheUser(t *testing.T) {
	window := &fakeWindow{}
	for name, arguments := range map[string]string{"password": `{"fields":[{"element":2,"text":"x"}]}`, "button": `{"fields":[{"element":3,"text":"x"}]}`, "none": `{"fields":[]}`} {
		if _, err := (TypeInBrowser{window}).Prepare(t.Context(), Scope{}, json.RawMessage(arguments)); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	if _, err := (OpenInBrowser{window}).Prepare(t.Context(), Scope{}, json.RawMessage(`{"url":"http://127.0.0.1:4823/"}`)); err == nil {
		t.Error("opened an internal address")
	}
	call, err := HandOverBrowser{window}.Prepare(t.Context(), Scope{}, json.RawMessage(`{"request":"Sign in"}`))
	if err != nil || !call.IsQuestion || !strings.Contains(call.Details.(QuestionDetails).Question, "Sign in") || !slices.Equal(window.done, []string{"show"}) {
		t.Fatalf("got %+v, %v", call, err)
	}
}
