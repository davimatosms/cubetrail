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
