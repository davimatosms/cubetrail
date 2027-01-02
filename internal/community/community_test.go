package community

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/davimatosms/cubetrail/internal/memory"
)

func tradebot() File {
	return NewFile(File{Name: "Tradebot", Role: "Studies the market", Color: "teal", Accessory: "visor", MaxSteps: 8, Instructions: "You never place orders."})
}

func TestOnlyOwnAgentsAreShared(t *testing.T) {
	templates, err := memory.AgentTemplates()
	if err != nil {
		t.Fatal(err)
	}
	for _, template := range templates {
		file := tradebot()
		file.Instructions = "\n" + strings.ToUpper(template.Instructions) + "  \n"
		if file.CheckOriginal() == nil {
			t.Errorf("%s was shared with another name", template.ID)
		}
		file.Instructions = template.Instructions + "\n- Use Flutter."
		if err := file.CheckOriginal(); err != nil {
			t.Errorf("changed %s: %v", template.ID, err)
		}
	}
	empty := tradebot()
	empty.Instructions = " \n"
	if empty.CheckOriginal() == nil {
		t.Error("an agent without instructions was shared")
	}
}

func TestSubmissionFitsGitHub(t *testing.T) {
	file := tradebot()
	short, err := file.Submit()
	if err != nil || short.Text != "" {
		t.Fatalf("short=%+v err=%v", short, err)
	}
	address, err := url.Parse(short.URL)
	if err != nil || !strings.Contains(address.Query().Get("body"), "You never place orders.") || address.Query().Get("title") != "Agent: Tradebot" {
		t.Fatalf("url=%s err=%v", short.URL, err)
	}
	file.Instructions = strings.Repeat("Ação longa. ", 2000)
	long, err := file.Submit()
	if err != nil || len(long.URL) > maxAddress || !strings.Contains(long.Text, "Ação longa.") {
		t.Fatalf("address=%d text=%d err=%v", len(long.URL), len(long.Text), err)
	}
}

func TestSecretIsNoticed(t *testing.T) {
	file := tradebot()
	if file.HasSecret() {
		t.Error("a plain agent has no secret")
	}
	file.Skills = []Skill{{Name: "send", Description: "Sends", Steps: "Use password=hunter2"}}
	if !file.HasSecret() {
		t.Error("the password went unnoticed")
	}
}

func TestListLeavesBadAgentsOut(t *testing.T) {
	bad := func(change func(*Agent)) Agent {
		agent := Agent{File: tradebot(), ID: "bad", Author: "someone"}
		change(&agent)
		return agent
	}
	content, err := json.Marshal([]Agent{
		{File: tradebot(), ID: "tradebot", Author: "someone"},
		bad(func(a *Agent) { a.Version = 2 }),
		bad(func(a *Agent) { a.Color = "black" }),
		bad(func(a *Agent) { a.Author = "<b>x</b>" }),
		bad(func(a *Agent) { a.Skills = []Skill{{Name: "../x", Description: "a", Steps: "b"}} }),
	})
	if err != nil {
		t.Fatal(err)
	}
	status := http.StatusOK
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(status)
		_, _ = w.Write(content)
	}))
	defer site.Close()
	agents, err := List(t.Context(), site.URL)
	if err != nil || len(agents) != 1 || agents[0].ID != "tradebot" || agents[0].Skills == nil {
		t.Fatalf("agents=%+v err=%v", agents, err)
	}
	status = http.StatusNotFound
	if _, err := List(t.Context(), site.URL); err == nil {
		t.Error("a missing list looked empty")
	}
}
