package api

import (
	"bytes"
	"testing"
	"time"
)

func TestSettingsChangeReachesTheOtherWindow(t *testing.T) {
	server, _ := newServerWithStore(t)
	if got := call(t, server, "GET", "/api/settings", "", 200); got["island"] != true {
		t.Fatalf("a new installation shows the island, got %v", got["island"])
	}
	subscription := server.hub.Subscribe()
	defer subscription.Cancel()

	if got := call(t, server, "PATCH", "/api/settings", `{"island":false}`, 200); got["island"] != false || got["animations"] != true {
		t.Fatalf("got %v", got)
	}
	select {
	case event := <-subscription.Events:
		if !bytes.Contains(event, []byte(`"settings.updated"`)) {
			t.Fatalf("got %s", event)
		}
	case <-time.After(time.Second):
		t.Fatal("no event")
	}
}

func TestShortcutNeedsTwoModifiers(t *testing.T) {
	server, _ := newServerWithStore(t)
	if got := call(t, server, "GET", "/api/settings", "", 200); got["shortcut_on"] != true || got["shortcut"] != "Alt+Shift+Space" {
		t.Fatalf("got %v", got)
	}
	for _, shortcut := range []string{"", "Space", "Meta+KeyC", "Control+Alt+Enter", "Control+Alt+KeyA+KeyB"} {
		call(t, server, "PATCH", "/api/settings", `{"shortcut":"`+shortcut+`"}`, 400)
	}
	if got := call(t, server, "PATCH", "/api/settings", `{"shortcut":"Control+Alt+KeyA","shortcut_on":false}`, 200); got["shortcut"] != "Control+Alt+KeyA" || got["shortcut_on"] != false {
		t.Fatalf("got %v", got)
	}
}
