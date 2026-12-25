package api

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/davimatosms/cubetrail/internal/domain"
	"github.com/davimatosms/cubetrail/internal/memory"
)

// addFile puts a file in a thread, in a message with the given role.
func addFile(t *testing.T, store *memory.Store, thread domain.Thread, role domain.MessageRole, agentID, name string, content string) domain.Attachment {
	t.Helper()
	file, err := domain.NewAttachment(thread.ID, name, []byte(content), time.Now().UTC())
	if err != nil {
		t.Fatal(err)
	}
	if err := store.SaveAttachment(t.Context(), file, []byte(content)); err != nil {
		t.Fatal(err)
	}
	message := domain.Message{ID: domain.NewID(), ThreadID: thread.ID, Role: role, AgentID: agentID, Content: "x", Status: domain.StatusComplete, CreatedAt: time.Now().UTC()}
	if _, err := store.AppendMessage(t.Context(), message, file.ID); err != nil {
		t.Fatal(err)
	}
	return file
}

func TestLibraryListsOnlyWhatAgentsMade(t *testing.T) {
	server, store := newServerWithStore(t)
	agents, err := store.Agents(t.Context())
	if err != nil || len(agents) < 2 {
		t.Fatalf("agents=%d err=%v", len(agents), err)
	}
	owner, guest := agents[0].ID, agents[1].ID
	thread, err := domain.NewThread(owner, "Report", time.Now().UTC())
	if err != nil {
		t.Fatal(err)
	}
	if err := store.CreateThread(t.Context(), thread); err != nil {
		t.Fatal(err)
	}
	addFile(t, store, thread, domain.RoleUser, "", "sent.txt", "from the user")
	for index := range createdFilesPage {
		addFile(t, store, thread, domain.RoleTool, owner, fmt.Sprintf("%d.md", index), "x")
	}
	addFile(t, store, thread, domain.RoleTool, guest, "newest.md", "x")

	type page struct {
		Files      []createdFileResponse `json:"files"`
		NextBefore int64                 `json:"next_before"`
	}
	list := func(query string) (result page) {
		t.Helper()
		response := respond(server, newRequest("GET", "/api/files"+query, ""))
		if response.Code != 200 || json.Unmarshal(response.Body.Bytes(), &result) != nil {
			t.Fatalf("%s: %d %s", query, response.Code, response.Body)
		}
		return result
	}
	first := list("")
	if len(first.Files) != createdFilesPage || first.NextBefore == 0 {
		t.Fatalf("first page: %d files, next=%d", len(first.Files), first.NextBefore)
	}
	if newest := first.Files[0]; newest.Name != "newest.md" || newest.AgentID != guest || newest.OwnerID != owner || newest.ThreadID != thread.ID {
		t.Fatalf("newest=%+v", newest)
	}
	if last := list(fmt.Sprintf("?before=%d", first.NextBefore)); len(last.Files) != 1 || last.Files[0].Name != "0.md" || last.NextBefore != 0 {
		t.Fatalf("last page: %+v", last)
	}
	if filtered := list("?agent_id=" + guest); len(filtered.Files) != 1 {
		t.Fatalf("filtered: %+v", filtered)
	}
}

func TestOnlyPDFsOpenOutsideTheSandbox(t *testing.T) {
	server, store := newServerWithStore(t)
	agents, err := store.Agents(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	thread, err := domain.NewThread(agents[0].ID, "Files", time.Now().UTC())
	if err != nil {
		t.Fatal(err)
	}
	if err := store.CreateThread(t.Context(), thread); err != nil {
		t.Fatal(err)
	}
	for name, test := range map[string]struct {
		content, frame string
		isSandboxed    bool
	}{
		"report.pdf": {"%PDF-1.4\n", "SAMEORIGIN", false},
		"page.html":  {"<script>alert(1)</script>", "DENY", true},
		"fake.pdf":   {"<script>alert(1)</script>", "DENY", true}, // The type comes from the content.
	} {
		file := addFile(t, store, thread, domain.RoleTool, agents[0].ID, name, test.content)
		header := respond(server, newRequest("GET", "/api/attachments/"+file.ID, "")).Header()
		if header.Get("X-Frame-Options") != test.frame || strings.HasPrefix(header.Get("Content-Security-Policy"), "sandbox") != test.isSandboxed || strings.HasPrefix(header.Get("Content-Type"), "text/html") {
			t.Errorf("%s: %v", name, header)
		}
	}
}
