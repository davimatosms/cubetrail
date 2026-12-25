package apps

import (
	"encoding/json"
	"testing"

	"github.com/davimatosms/cubetrail/internal/domain"
	"github.com/davimatosms/cubetrail/internal/tools"
)

func TestEditChangesOnlyTextsOfTheRequest(t *testing.T) {
	arguments := map[string]json.RawMessage{"to": json.RawMessage(`"a@x.test"`), "body": json.RawMessage(`"old"`), "labels": json.RawMessage(`["x"]`), "draft": json.RawMessage(`true`)}
	raw, err := json.Marshal(arguments)
	if err != nil {
		t.Fatal(err)
	}
	call := appTool{tool: domain.AppTool{Name: "send"}}.call(tools.Scope{}, raw, arguments)
	edited, err := call.Edit(map[string]string{"body": "new \"line\"\n"})
	if err != nil {
		t.Fatal(err)
	}
	if got, want := string(edited.Details.(CallDetails).Arguments), `{"body":"new \"line\"\n","draft":true,"labels":["x"],"to":"a@x.test"}`; got != want {
		t.Fatalf("got %s, want %s", got, want)
	}
	if string(arguments["body"]) != `"old"` {
		t.Fatal("the original request changed")
	}
	for _, name := range []string{"cc", "labels", "draft"} {
		if _, err := call.Edit(map[string]string{name: "x"}); err == nil {
			t.Errorf("accepted %s", name)
		}
	}
}
