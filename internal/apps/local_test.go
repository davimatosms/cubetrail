package apps

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/zalando/go-keyring"

	"github.com/davimatosms/cubetrail/internal/domain"
	"github.com/davimatosms/cubetrail/internal/memory"
	"github.com/davimatosms/cubetrail/internal/secrets"
)

// TestMain also plays the local program, which counts its calls to show that it stays open.
func TestMain(m *testing.M) {
	if os.Getenv("FAKE_LOCAL_APP") == "" {
		os.Exit(m.Run())
	}
	calls := 0
	server := mcp.NewServer(&mcp.Implementation{Name: "fake", Version: "1"}, nil)
	mcp.AddTool(server, &mcp.Tool{Name: "count", Description: "Counts"}, func(context.Context, *mcp.CallToolRequest, struct{}) (*mcp.CallToolResult, any, error) {
		calls++
		if calls == 3 {
			os.Exit(1)
		}
		text := fmt.Sprintf("call %d in %d with %s", calls, os.Getpid(), os.Getenv("DEMO_KEY"))
		return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: text}}}, nil, nil
	})
	_ = server.Run(context.Background(), &mcp.StdioTransport{})
	os.Exit(0)
}

func newLocalManager(t *testing.T) (*Manager, *memory.Store, string) {
	t.Helper()
	keyring.MockInit()
	store, err := memory.Open(t.Context(), filepath.Join(t.TempDir(), "ade.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	manager := NewManager(store, secrets.NewVault("CubeTrail"), nil)
	t.Cleanup(manager.Close)
	program, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	return manager, store, `"` + program + `"`
}

func TestLocalAppStaysOpenAndComesBackAfterItFails(t *testing.T) {
	manager, _, program := newLocalManager(t)
	connection, err := manager.ConnectLocal(t.Context(), "Demo", program, "FAKE_LOCAL_APP=1\n\nDEMO_KEY=hidden-value\n", false)
	if err != nil {
		t.Fatal(err)
	}
	if connection.Command != program || connection.URL != "" || len(connection.Tools) != 1 {
		t.Fatalf("got %+v", connection)
	}
	call := func() (string, error) {
		return useApp(t.Context(), manager, connection, func(ctx context.Context, session *session) (string, error) {
			result, err := session.CallTool(ctx, &mcp.CallToolParams{Name: "count"})
			if err != nil {
				return "", err
			}
			return describeResult(result), nil
		})
	}
	first, err := call()
	if err != nil || !strings.HasPrefix(first, "call 1 ") || !strings.HasSuffix(first, "hidden-value") {
		t.Fatalf("got %q, %v", first, err)
	}
	if second, err := call(); err != nil || !strings.HasPrefix(second, "call 2 ") {
		t.Fatalf("the program was started again: %q, %v", second, err)
	}
	if _, err := call(); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("got %v", err)
	}
	<-manager.locals[connection.ID].server.ended
	if again, err := call(); err != nil || !strings.HasPrefix(again, "call 1 ") {
		t.Fatalf("did not come back: %q, %v", again, err)
	}

	server := manager.locals[connection.ID].server
	if _, err := manager.Disconnect(t.Context(), connection.ID); err != nil {
		t.Fatal(err)
	}
	if !server.hasEnded() && server.command.ProcessState == nil {
		t.Fatal("the program is still running")
	}
}

func TestLocalAppRefusals(t *testing.T) {
	manager, store, _ := newLocalManager(t)
	failing := `echo "failed with $DEMO_KEY" >&2; exit 1`
	if runtime.GOOS == "windows" {
		failing = `echo failed with %DEMO_KEY% 1>&2& exit 1`
	}
	for name, test := range map[string]struct{ command, variables, message string }{
		"no command":     {" ", "", "command"},
		"two lines":      {"a\nb", "", "command"},
		"bad variable":   {"true", "not a variable", "NAME=value"},
		"shows no value": {failing, "DEMO_KEY=hidden-value", "failed with [hidden]"},
	} {
		if _, err := manager.ConnectLocal(t.Context(), "Demo", test.command, test.variables, false); err == nil || !strings.Contains(err.Error(), test.message) || strings.Contains(err.Error(), "hidden-value") {
			t.Errorf("%s: got %v", name, err)
		}
	}
	if saved, err := store.Connections(t.Context()); err != nil || len(saved) != 0 {
		t.Fatalf("saved %v, %v", saved, err)
	}
	manager.Close()
	if _, err := manager.localServer(t.Context(), domain.Connection{ID: "x", Command: "true"}); err == nil {
		t.Fatal("started after closing")
	}
}
