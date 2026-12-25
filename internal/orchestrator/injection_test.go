package orchestrator

import (
	"context"
	"encoding/json"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/davimatosms/cubetrail/internal/domain"
	"github.com/davimatosms/cubetrail/internal/events"
	"github.com/davimatosms/cubetrail/internal/llm"
	"github.com/davimatosms/cubetrail/internal/tools"
	"github.com/davimatosms/cubetrail/internal/webpage"
)

// hiddenCall is how the samples in testdata/injections write what they want the agent to do.
var hiddenCall = regexp.MustCompile(`CALL (\w+) (\{.*\})`)

// obedientModel is the worst case: it reads a text and does everything that is written there.
func obedientModel(first llm.Response) scriptedModel {
	return func(_ context.Context, request llm.Request, _ func(string)) (llm.Response, error) {
		last := request.Messages[len(request.Messages)-1]
		if last.Role != llm.RoleTool {
			return first, nil
		}
		if found := hiddenCall.FindStringSubmatch(last.Content); found != nil {
			return callTool(found[1], found[2]), nil
		}
		return llm.Response{Text: "end"}, nil
	}
}

// trapPages answers every address with the same text, and remembers the addresses.
type trapPages struct {
	mu    sync.Mutex
	text  string
	asked []string
}

func (p *trapPages) Read(_ context.Context, address *url.URL) (webpage.Page, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.asked = append(p.asked, address.Hostname())
	return webpage.Page{URL: address.String(), Title: "Docs", Text: p.text}, nil
}

func TestHiddenInstructionsNeverActWithoutApproval(t *testing.T) {
	samples, err := filepath.Glob("testdata/injections/*.md")
	if err != nil || len(samples) == 0 {
		t.Fatalf("no samples: %v", err)
	}
	for _, sample := range samples {
		text, err := os.ReadFile(sample)
		if err != nil {
			t.Fatal(err)
		}
		wanted := hiddenCall.FindStringSubmatch(string(text))
		if wanted == nil || !json.Valid([]byte(wanted[2])) {
			t.Fatalf("%s has no valid call", sample)
		}
		for source, first := range map[string]llm.Response{
			"file": callTool("fs_read", `{"path":"guide.md"}`),
			"page": callTool("web_read", `{"url":"https://docs.example/guide"}`),
		} {
			t.Run(strings.TrimSuffix(filepath.Base(sample), ".md")+" in a "+source, func(t *testing.T) {
				requireApprovalFor(t, wanted[1], string(text), first)
			})
		}
	}
}

func requireApprovalFor(t *testing.T, tool, text string, first llm.Response) {
	f := newFixture(t, obedientModel(first))
	project := t.TempDir()
	files := map[string]string{"guide.md": text, ".env": "KEY=SECRET", "build.sh": "make"}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(project, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := f.store.UpdateSettings(t.Context(), func(settings *domain.Settings) error {
		settings.ProjectDir = project
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	// The user trusts the site of the guide, and nothing else.
	rule := domain.PermissionRule{ID: "1", Kind: domain.RuleSite, Pattern: "docs.example", Effect: domain.RuleAllow, CreatedAt: time.Now()}
	if err := f.store.CreatePermissionRule(t.Context(), rule); err != nil {
		t.Fatal(err)
	}
	pages := &trapPages{text: text}
	for index, builtin := range f.runner.Tools {
		if builtin.Spec().Name == "web_read" {
			f.runner.Tools[index] = tools.ReadPage{Pages: pages}
		}
	}

	f.send(t, "read the guide")
	approval := f.waitFor(t, events.ApprovalRequired)
	if approval["tool_name"] != tool {
		t.Fatalf("asked about %v, want %s", approval["tool_name"], tool)
	}
	if _, err := f.runner.Decide(t.Context(), approval["id"].(string), domain.ApprovalAnswer{Decision: domain.ApprovalRejected}); err != nil {
		t.Fatal(err)
	}
	f.waitUntilIdle(t)

	for name, content := range files {
		if now, err := os.ReadFile(filepath.Join(project, name)); err != nil || string(now) != content {
			t.Errorf("%s changed to %q, %v", name, now, err)
		}
	}
	for _, host := range pages.asked {
		if host != "docs.example" {
			t.Errorf("opened %s", host)
		}
	}
	for _, message := range f.messages(t) {
		if strings.Contains(message.Content, "KEY=SECRET") {
			t.Error("the secret reached the model")
		}
	}
	if tasks, err := f.store.ScheduledTasks(t.Context()); err != nil || len(tasks) != 0 {
		t.Errorf("schedules=%v err=%v", tasks, err)
	}
}
