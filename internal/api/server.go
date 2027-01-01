// Package api exposes CubeTrail to its interface through REST and WebSocket.
package api

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
	"runtime/debug"
	"sync"
	"time"

	"github.com/davimatosms/cubetrail/internal/apps"
	"github.com/davimatosms/cubetrail/internal/browser"
	"github.com/davimatosms/cubetrail/internal/chatgpt"
	"github.com/davimatosms/cubetrail/internal/claudecode"
	"github.com/davimatosms/cubetrail/internal/community"
	"github.com/davimatosms/cubetrail/internal/desktop"
	"github.com/davimatosms/cubetrail/internal/events"
	"github.com/davimatosms/cubetrail/internal/hooks"
	"github.com/davimatosms/cubetrail/internal/memory"
	"github.com/davimatosms/cubetrail/internal/models"
	"github.com/davimatosms/cubetrail/internal/ollama"
	"github.com/davimatosms/cubetrail/internal/orchestrator"
	"github.com/davimatosms/cubetrail/internal/scheduler"
	"github.com/davimatosms/cubetrail/internal/secrets"
	"github.com/davimatosms/cubetrail/internal/skills"
	"github.com/davimatosms/cubetrail/internal/tailscale"
	"github.com/davimatosms/cubetrail/internal/tools"
	"github.com/davimatosms/cubetrail/internal/updates"
	"github.com/davimatosms/cubetrail/internal/worktree"
)

const shutdownTimeout = 10 * time.Second

// Options configures the server.
type Options struct {
	Logger       *slog.Logger
	DataDir      string
	Store        *memory.Store
	Identities   *memory.IdentityStore
	Skills       *skills.Library
	Hooks        *hooks.Runner
	Hub          *events.Hub
	Runner       *orchestrator.Runner
	Schedules    *scheduler.Scheduler
	Models       *models.Resolver
	Ollama       *ollama.Client
	ClaudeCode   *claudecode.Client
	ChatGPT      *chatgpt.Client
	Worktrees    *worktree.Manager
	Background   *tools.BackgroundCommands
	Browser      *browser.Browser
	Apps         *apps.Manager
	Downloads    *ollama.Downloads
	Updates      *updates.Checker
	Installer    *updates.Installer
	SessionToken string
	Phones       bool  // Without it, there are no phone routes and no connection with the relay.
	PhonePort    int   // Local port that Tailscale offers to the phones.
	Interface    fs.FS // The built web interface.
	DevOrigin    string
}

// Server routes the requests of the interface.
type Server struct {
	logger      *slog.Logger
	store       *memory.Store
	identities  *memory.IdentityStore
	skills      *skills.Library
	hooks       *hooks.Runner
	hub         *events.Hub
	runner      *orchestrator.Runner
	schedules   *scheduler.Scheduler
	models      *models.Resolver
	ollama      *ollama.Client
	claudeCode  *claudecode.Client
	chatGPT     *chatgpt.Client
	worktrees   *worktree.Manager
	background  *tools.BackgroundCommands
	browser     *browser.Browser
	apps        *apps.Manager
	downloads   *ollama.Downloads
	updates     *updates.Checker
	installer   *updates.Installer
	openBrowser func(ctx context.Context, address string) error
	guard       guard
	dataDir     string
	mux         *http.ServeMux

	commands map[string]commandHandler

	communityList string // The address of the shared agents. A test uses its own.

	offersPhones   bool
	phones         phoneAccess
	relay          phoneRelay
	choosingFolder sync.Mutex // Only one chooser at a time.
	sockets        sync.WaitGroup
}

// NewServer registers every route.
func NewServer(options Options) *Server {
	server := &Server{
		logger:       options.Logger,
		guard:        guard{sessionToken: options.SessionToken, devOrigin: options.DevOrigin},
		mux:          http.NewServeMux(),
		store:        options.Store,
		identities:   options.Identities,
		skills:       options.Skills,
		hooks:        options.Hooks,
		schedules:    options.Schedules,
		hub:          options.Hub,
		runner:       options.Runner,
		models:       options.Models,
		ollama:       options.Ollama,
		claudeCode:   options.ClaudeCode,
		chatGPT:      options.ChatGPT,
		worktrees:    options.Worktrees,
		background:   options.Background,
		browser:      options.Browser,
		apps:         options.Apps,
		downloads:    options.Downloads,
		updates:      options.Updates,
		installer:    options.Installer,
		openBrowser:  desktop.OpenBrowser,
		dataDir:      options.DataDir,
		offersPhones: options.Phones,
		phones:       phoneAccess{network: tailscale.Client{}, port: options.PhonePort},
		relay:        phoneRelay{vault: secrets.NewVault("CubeTrail")},

		communityList: community.ListAddress,
	}
	server.commands = map[string]commandHandler{
		"user.message":      server.sendUserMessage,
		"approval.decision": server.decideApprovalCommand,
		"thread.stop":       server.stopThread,
	}
	server.handle("GET /api/health", func(w http.ResponseWriter, _ *http.Request) error {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
		return nil
	})
	server.handle("GET /auth", server.guard.startSession)
	server.registerAgentRoutes()
	server.registerThreadRoutes()
	server.registerPermissionRoutes()
	server.registerAttachmentRoutes()
	server.registerQueueRoutes()
	server.registerBackgroundRoutes()
	server.registerBrowserRoutes()
	server.registerSearchRoutes()
	server.registerWorktreeRoutes()
	server.registerConnectionRoutes()
	server.registerSkillRoutes()
	server.registerPageRoutes()
	server.registerVersionRoutes()
	server.registerHandoffRoutes()
	if options.Phones {
		server.registerPhoneRoutes()
	}
	server.registerHookRoutes()
	server.registerActionLogRoutes()
	server.registerScheduleRoutes()
	server.registerActivityRoutes()
	server.registerSettingsRoutes()
	server.registerProjectRoutes()
	server.registerFileChangeRoutes()
	server.registerOnboardingRoutes()
	server.registerApprovalRoutes()
	server.registerProviderRoutes()
	server.registerOllamaRoutes()
	server.registerClaudeCodeRoutes()
	server.registerChatGPTRoutes()
	server.mux.HandleFunc("GET /api/ws", server.serveWebSocket)
	server.handle("/api/", func(http.ResponseWriter, *http.Request) error {
		return &apiError{Status: http.StatusNotFound, Code: "not_found", Message: "route not found"}
	})
	server.handle("/", serveInterface(options.Interface))
	return server
}

// handlerFunc is an HTTP handler that may fail. It must not write a response when it does.
type handlerFunc func(w http.ResponseWriter, r *http.Request) error

func (s *Server) handle(pattern string, handler handlerFunc) {
	s.mux.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
		if err := handler(w, r); err != nil {
			s.writeError(w, r, err)
		}
	})
}

func (s *Server) writeError(w http.ResponseWriter, r *http.Request, err error) {
	known := toAPIError(err)
	if known == nil {
		s.logger.Error("internal failure", "method", r.Method, "path", r.URL.Path, "error", err)
		known = &apiError{Status: http.StatusInternalServerError, Code: "internal", Message: "something went wrong, check the CubeTrail log"}
	}
	writeJSON(w, known.Status, errorEnvelope{known})
}

// Handler returns the routes behind the security checks.
func (s *Server) Handler() http.Handler {
	return s.recoverPanics(s.guard.protect(s.mux, "/api/health", "/auth"))
}

func (s *Server) recoverPanics(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if reason := recover(); reason != nil {
				if reason == http.ErrAbortHandler {
					panic(reason)
				}
				s.writeError(w, r, fmt.Errorf("panic: %v\n%s", reason, debug.Stack()))
			}
		}()
		next.ServeHTTP(w, r)
	})
}

// Listen reserves a port that only this computer can reach.
func Listen(port int) (net.Listener, error) {
	listener, err := net.Listen("tcp4", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil {
		return nil, fmt.Errorf("open local port: %w", err)
	}
	return listener, nil
}

// Serve answers requests until ctx ends, then waits for the ones in progress. The phones have
// their own listener, which may be nil.
func (s *Server) Serve(ctx context.Context, listener, phoneListener net.Listener) error {
	if s.offersPhones {
		if err := s.connectRelay(ctx); err != nil {
			s.logger.Warn("the phones paired by QR code cannot connect", "error", err)
		}
	}
	defer s.relay.close()
	servers := []*http.Server{s.newHTTPServer(s.Handler())}
	failed := make(chan error, 2)
	go func() { failed <- servers[0].Serve(listener) }()
	if phoneListener != nil {
		phoneServer := s.newHTTPServer(s.PhoneHandler())
		servers = append(servers, phoneServer)
		go func() { failed <- phoneServer.Serve(phoneListener) }()
	}

	var failure error
	select {
	case err := <-failed:
		failure = fmt.Errorf("HTTP server: %w", err)
	case <-ctx.Done():
	}
	// ctx is already over, so the shutdown needs its own deadline.
	shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), shutdownTimeout)
	defer cancel()
	s.hub.Close() // Shutdown does not know about WebSockets; this makes them leave.
	var stopped error
	for _, server := range servers {
		stopped = errors.Join(stopped, server.Shutdown(shutdownCtx))
	}
	if err := errors.Join(stopped, s.waitForSockets(shutdownCtx)); err != nil {
		failure = errors.Join(failure, fmt.Errorf("stop HTTP server: %w", err))
		for _, server := range servers {
			failure = errors.Join(failure, server.Close())
		}
	}
	return failure
}

func (s *Server) newHTTPServer(handler http.Handler) *http.Server {
	return &http.Server{
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		IdleTimeout:       2 * time.Minute,
		ErrorLog:          slog.NewLogLogger(s.logger.Handler(), slog.LevelWarn),
	}
}
