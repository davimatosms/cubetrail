package tools

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/davimatosms/cubetrail/internal/domain"
)

type fakeTool struct {
	name string
	core bool
}

func (f fakeTool) Spec() Spec {
	return Spec{Name: f.name, Summary: "faz " + f.name, Schema: json.RawMessage(`{"type":"object"}`), Core: f.core}
}

func (f fakeTool) Prepare(context.Context, Scope, json.RawMessage) (Call, error) {
	return Call{Title: f.name}, nil
}

func specNames(box *Toolbox) string {
	var names []string
	for _, spec := range box.Specs() {
		names = append(names, spec.Name)
	}
	return strings.Join(names, " ")
}

func TestExtraToolsAreLoadedOnDemand(t *testing.T) {
	box := NewToolbox([]Tool{fakeTool{"core", true}, fakeTool{"extra", false}, fakeTool{"rare", false}})
	catalog := box.Catalog()
	if got := specNames(box); got != "core load_tool" || strings.Contains(catalog, "core") || !strings.Contains(catalog, "extra") {
		t.Fatalf("specs=%q catalog=%q", got, catalog)
	}
	call, err := box.Prepare(t.Context(), Scope{}, "load_tool", json.RawMessage(`{"name":"extra"}`))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := call.Run(t.Context()); err != nil {
		t.Fatal(err)
	}
	if got := specNames(box); got != "core extra load_tool" || box.Catalog() != catalog {
		t.Fatalf("got %q", got)
	}
	for name, arguments := range map[string]string{"nada": `{}`, "load_tool": `{"name":"nada"}`} {
		if _, err := box.Prepare(t.Context(), Scope{}, name, json.RawMessage(arguments)); err == nil {
			t.Errorf("%s %s: expected an error", name, arguments)
		}
	}
}

func TestUnclassifiedCallsNeedApproval(t *testing.T) {
	trusted := domain.Agent{Permissions: domain.Permissions{domain.ActionReadFiles: domain.PolicyAllow}}
	cases := map[string]struct {
		call Call
		want bool
	}{
		"forgot to classify": {Call{Action: domain.ActionReadFiles}, true},
		"allowed action":     {Call{Action: domain.ActionReadFiles, Risk: RiskFollowsPolicy}, false},
		"other action":       {Call{Action: domain.ActionWriteFiles, Risk: RiskFollowsPolicy}, true},
		"harmless":           {Call{Risk: RiskNone}, false},
	}
	for name, tc := range cases {
		if got := tc.call.NeedsApproval(trusted); got != tc.want {
			t.Errorf("%s: got %v", name, got)
		}
	}
}

func TestTruncateKeepsBothEnds(t *testing.T) {
	if got := Truncate("ação", 4); got != "ação" {
		t.Fatalf("got %q", got)
	}
	got := Truncate("ã"+strings.Repeat("x", 100)+"é", 9)
	if !strings.HasPrefix(got, "ãxxxxx\n") || !strings.HasSuffix(got, "\nxxé") || !strings.Contains(got, "93 characters") {
		t.Fatalf("got %q", got)
	}
}
