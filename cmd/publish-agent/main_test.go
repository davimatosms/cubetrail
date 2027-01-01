package main

import (
	"net/url"
	"strings"
	"testing"

	"github.com/davimatosms/cubetrail/internal/community"
)

func TestAgentGoesFromTheAppToTheList(t *testing.T) {
	file := community.NewFile(community.File{Name: "Tradebot", Role: "Studies", Color: "teal", Accessory: "visor", MaxSteps: 8, Instructions: "Show ```code``` & <b>.\nNever place orders."})
	submission, err := file.Submit()
	if err != nil {
		t.Fatal(err)
	}
	address, err := url.Parse(submission.URL)
	if err != nil {
		t.Fatal(err)
	}
	body := strings.ReplaceAll(address.Query().Get("body"), "\n", "\r\n") // GitHub changes the line endings.
	agent, err := readAgent(body, "Some-User")
	if err != nil || agent.Instructions != file.Instructions || agent.Author != "Some-User" || agent.ID != "some-user-tradebot" {
		t.Fatalf("agent=%+v err=%v", agent, err)
	}
	list, err := addTo([]byte("[]"), agent)
	if err != nil {
		t.Fatal(err)
	}
	agent.Role = "Studies more"
	list, err = addTo(list, agent)
	if err != nil || strings.Count(string(list), `"id"`) != 1 || !strings.Contains(string(list), "Studies more") {
		t.Fatalf("list=%s err=%v", list, err)
	}
	if _, err := readAgent(strings.Replace(body, `"role"`, `"author": "other", "role"`, 1), "Some-User"); err == nil {
		t.Error("the text chose the author")
	}
	if _, err := readAgent("hello", "Some-User"); err == nil {
		t.Error("an issue without an agent was accepted")
	}
}
