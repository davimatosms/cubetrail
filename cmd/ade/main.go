// Command ade is the CubeTrail server.
package main

import (
	"context"
	"crypto/rand"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"os"
	"os/signal"
	"syscall"
	_ "time/tzdata" // Time zones for computers that do not have them.

	"github.com/davimatosms/cubetrail/internal/api"
	"github.com/davimatosms/cubetrail/internal/apps"
	"github.com/davimatosms/cubetrail/internal/browser"
	"github.com/davimatosms/cubetrail/internal/chatgpt"
	"github.com/davimatosms/cubetrail/internal/claudecode"
	"github.com/davimatosms/cubetrail/internal/config"
	"github.com/davimatosms/cubetrail/internal/datadir"
	"github.com/davimatosms/cubetrail/internal/desktop"
	"github.com/davimatosms/cubetrail/internal/events"
	"github.com/davimatosms/cubetrail/internal/hooks"
	"github.com/davimatosms/cubetrail/internal/logging"
	"github.com/davimatosms/cubetrail/internal/memory"
	"github.com/davimatosms/cubetrail/internal/models"
	"github.com/davimatosms/cubetrail/internal/notify"
	"github.com/davimatosms/cubetrail/internal/ollama"
	"github.com/davimatosms/cubetrail/internal/orchestrator"
	"github.com/davimatosms/cubetrail/internal/scheduler"
	"github.com/davimatosms/cubetrail/internal/secrets"
	"github.com/davimatosms/cubetrail/internal/skills"
	"github.com/davimatosms/cubetrail/internal/tools"
	"github.com/davimatosms/cubetrail/internal/triggers"
	"github.com/davimatosms/cubetrail/internal/updates"
	"github.com/davimatosms/cubetrail/internal/worktree"
	"github.com/davimatosms/cubetrail/web"
)

// version is set by the script that makes the installer.
var version string

// offersPhones is off while the phone access waits for the safeguards in infra/relay/README.md.
// The settings page also has to show PhoneSection again.
const offersPhones = false

func main() {
	// When the window dies, writing to its closed pipe would kill the server before it saves the answers.
	// Not signal.Ignore: the commands of the agents would inherit it.
	signal.Notify(make(chan os.Signal, 1), syscall.SIGPIPE)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	err := run(ctx, os.Args[1:], os.Getenv, os.Stdin, os.Stderr)
	if err != nil && !errors.Is(err, flag.ErrHelp) {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

// run owns the whole lifecycle: it returns only after everything it opened is closed.
func run(ctx context.Context, args []string, getenv func(string) string, input io.Reader, output io.Writer) (err error) {
	cfg, err := config.Load(args, getenv, output)
	if err != nil {
		return err
	}
	if cfg.StopWithInput {
		var stop context.CancelFunc
		ctx, stop = context.WithCancel(ctx)
		defer stop()
		go func() {
			_, _ = io.Copy(io.Discard, input) // Any end of the input means that the app is gone.
			stop()
		}()
	}
	logger := logging.New(output, cfg.LogLevel)

	dataDir, err := datadir.Open(cfg.DataDir)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, dataDir.Close()) }()

	store, err := memory.Open(ctx, dataDir.Join("ade.db"))
	if errors.Is(err, context.Canceled) {
		return nil // The user asked to quit while the server was still starting.
	}
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, store.Close()) }()

	if err := store.ExpirePendingApprovals(ctx); err != nil {
		return err
	}
	identities, err := memory.OpenIdentityStore(dataDir.Join("agents"))
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, identities.Close()) }()
	library, err := skills.Open(store, dataDir.Join("skills"))
	if err != nil {
		return err
	}
	if err := store.RemoveUnusedInitialTeam(ctx); err != nil {
		return err
	}
	agents, err := store.Agents(ctx)
	if err != nil {
		return err
	}
	if err := identities.RenameInitialTeam(agents); err != nil {
		return err
	}

	hub := events.NewHub()
	notifier := notify.Start(store, hub, desktop.ShowNotification, logger)
	defer notifier.Close()
	claudeCode := claudecode.NewClient()
	defer claudeCode.Close()
	vault := secrets.NewVault("CubeTrail")
	chatGPT := chatgpt.NewClient(vault, desktop.OpenBrowser)
	defer chatGPT.Close()
	localModels := ollama.NewClient(cfg.OllamaURL)
	downloads := ollama.NewDownloads(localModels, hub)
	defer downloads.Close()
	resolver := models.NewResolver(store, vault, claudeCode, chatGPT, cfg.OllamaURL)
	worktrees := worktree.NewManager(store, dataDir.Join("worktrees"))
	sandbox, err := tools.NewSandbox(cfg.DataDir)
	if err != nil {
		return fmt.Errorf("prepare the protection of commands: %w", err)
	}
	connectedApps := apps.NewManager(store, vault, desktop.OpenBrowser)
	defer connectedApps.Close()
	var schedules *scheduler.Scheduler
	defer func() {
		if schedules != nil {
			schedules.Close() // After the runner, which ends the tasks in progress.
		}
	}()
	var background *tools.BackgroundCommands
	background = tools.NewBackgroundCommands(func(threadID string) {
		hub.Publish(events.Event{Type: events.BackgroundUpdated, ThreadID: threadID, Payload: events.BackgroundUpdatedPayload{Commands: background.List(threadID)}})
	})
	defer background.Close() // After the runner, which could still start one.
	var window *browser.Browser
	window = browser.New(dataDir.Join("browser"), func(threadID string) {
		hub.Publish(events.Event{Type: events.BrowserUpdated, ThreadID: threadID, Payload: events.BrowserUpdatedPayload{URL: window.Address(threadID)}})
	})
	defer window.Close()
	actionHooks := &hooks.Runner{Store: store, Shell: sandbox}
	runner := orchestrator.NewRunner(orchestrator.Options{
		Store: store, Identities: identities, Hub: hub, Logger: logger,
		Models: resolver, Worktrees: worktrees, Apps: connectedApps, Skills: library, Hooks: actionHooks,
		Tools: tools.Builtin(identities, sandbox, background, window, tools.NamedEngine{Name: "Claude", SearchEngine: claudeCode}, tools.NamedEngine{Name: "ChatGPT", SearchEngine: chatGPT}),
	})
	defer runner.Close() // Runs before the database closes, so partial answers are saved.

	listener, err := api.Listen(cfg.Port)
	if err != nil {
		return err
	}
	if schedules, err = scheduler.Start(ctx, store, runner, triggers.Watcher{Store: store, Apps: connectedApps}, hub, logger); err != nil {
		return errors.Join(err, listener.Close())
	}
	// Always the next port, because Tailscale remembers it. CubeTrail works without the phones.
	phonePort := 0
	if cfg.Port != 0 {
		phonePort = cfg.Port + 1
	}
	var phoneListener net.Listener
	if offersPhones {
		if phoneListener, err = api.Listen(phonePort); err != nil {
			logger.Warn("phones cannot connect", "error", err)
			phoneListener = nil
		}
	}
	installer := updates.NewInstaller(cfg.DataDir, runner.IsAnyBusy, logger)
	defer installer.Close()
	sessionToken := rand.Text()
	server := api.NewServer(api.Options{Logger: logger, DataDir: cfg.DataDir, Store: store, Identities: identities, Skills: library, Hooks: actionHooks, Hub: hub, Runner: runner, Schedules: schedules, Models: resolver, Ollama: localModels, ClaudeCode: claudeCode, ChatGPT: chatGPT, Worktrees: worktrees, Background: background, Browser: window, Apps: connectedApps, Downloads: downloads, Updates: updates.NewChecker(version), Installer: installer, SessionToken: sessionToken, Phones: offersPhones, PhonePort: phonePort, Interface: web.Files(), DevOrigin: cfg.DevOrigin})

	logger.Info("server started", "address", listener.Addr().String(), "data_dir", cfg.DataDir)
	// Printed instead of logged: the address carries the session token.
	fmt.Fprintf(output, "Open CubeTrail at http://%s/auth?token=%s\n", listener.Addr(), sessionToken)

	err = server.Serve(ctx, listener, phoneListener)
	logger.Info("server stopped")
	return err
}
