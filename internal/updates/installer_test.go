package updates

import (
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"sync/atomic"
	"testing"
	"time"
)

// signImage signs content with a new key, which the test trusts instead of the real one.
func signImage(t *testing.T, content string) (Release, string) {
	t.Helper()
	public, private, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	real := publicKey
	t.Cleanup(func() { publicKey = real })
	publicKey = base64.StdEncoding.EncodeToString(public)
	image := filepath.Join(t.TempDir(), "CubeTrail.dmg")
	if err := os.WriteFile(image, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	release, err := Sign(private, "0.2.0", image)
	if err != nil {
		t.Fatal(err)
	}
	return release, image
}

func newTestInstaller(t *testing.T, isBusy func() bool) *Installer {
	t.Helper()
	ctx, cancel := context.WithCancel(t.Context())
	i := &Installer{app: filepath.Join(t.TempDir(), "CubeTrail.app"), folder: filepath.Join(t.TempDir(), "updates"), isBusy: isBusy, logger: slog.New(slog.DiscardHandler), ctx: ctx, cancel: cancel}
	t.Cleanup(i.Close)
	return i
}

func TestOnlyASignedReleaseIsTrusted(t *testing.T) {
	release, image := signImage(t, "an image")
	if !release.isTrusted() {
		t.Fatal("refused a signed release")
	}
	for name, change := range map[string]func(*Release){
		"version":      func(r *Release) { r.Version = "9.0.0" },
		"hash":         func(r *Release) { r.SHA256 = "00" + r.SHA256[2:] },
		"size":         func(r *Release) { r.Size++ },
		"no signature": func(r *Release) { r.Signature = "" },
		"bad text":     func(r *Release) { r.Signature = "***" },
	} {
		changed := release
		change(&changed)
		if changed.isTrusted() {
			t.Errorf("trusted a release with another %s", name)
		}
	}
	_, other, _ := ed25519.GenerateKey(nil)
	if _, err := Sign(other, "0.2.0", image); err == nil {
		t.Error("signed with a key that CubeTrail does not know")
	}
}

func TestDownloadRefusesAnotherFile(t *testing.T) {
	release, _ := signImage(t, "an image")
	content := "an image"
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte(content)) }))
	defer site.Close()
	real := diskImage
	defer func() { diskImage = real }()
	diskImage = site.URL
	i := newTestInstaller(t, nil)
	target := filepath.Join(t.TempDir(), "image")
	if err := i.download(t.Context(), release, target); err != nil {
		t.Fatal(err)
	}
	for _, content = range []string{"an imagE", "an image and more", "an"} {
		if err := i.download(t.Context(), release, target); err == nil {
			t.Errorf("accepted %q", content)
		}
	}

	if err := i.Download(release); err != nil {
		t.Fatal(err)
	}
	i.work.Wait()
	if got := i.State().Stage; got != StageFailed {
		t.Errorf("stage after a wrong file: %q", got)
	}
	unsigned := release
	unsigned.Signature = ""
	if err := i.Download(unsigned); !errors.Is(err, ErrUnavailable) {
		t.Errorf("unsigned release: %v", err)
	}
}

func TestInstallWaitsForTheAgents(t *testing.T) {
	var isBusy atomic.Bool
	var restarts atomic.Int32
	i := newTestInstaller(t, isBusy.Load)
	i.restart = func(string, string, string, func()) error { restarts.Add(1); return nil }
	if err := i.Install(true); !errors.Is(err, ErrNotReady) {
		t.Fatalf("without a download: %v", err)
	}
	isBusy.Store(true)
	i.state.Stage = StageReady
	if err := i.Install(false); err != nil || restarts.Load() != 0 || i.State().Stage != StageWaiting {
		t.Fatalf("err=%v restarts=%d state=%+v", err, restarts.Load(), i.State())
	}
	isBusy.Store(false)
	i.work.Wait()
	if restarts.Load() != 1 {
		t.Fatalf("restarts after the agents finished: %d", restarts.Load())
	}
}

func TestOnlyOneRestartAtATime(t *testing.T) {
	var isBusy atomic.Bool
	var restarts atomic.Int32
	i := newTestInstaller(t, isBusy.Load)
	i.restart = func(string, string, string, func()) error { restarts.Add(1); return nil }
	for name, first := range map[string]bool{"two clicks": true, "when done, then now": false} {
		restarts.Store(0)
		isBusy.Store(true)
		i.setStage(StageReady)
		for _, now := range []bool{first, true, true, false} {
			if err := i.Install(now); err != nil {
				t.Errorf("%s: %v", name, err)
			}
		}
		isBusy.Store(false)
		i.work.Wait()
		if restarts.Load() != 1 || i.State().Stage != StageRestarting {
			t.Errorf("%s: %d restarts, state %+v", name, restarts.Load(), i.State())
		}
	}
}

func TestAFailedRestartCanBeTriedAgain(t *testing.T) {
	var isBusy atomic.Bool
	failure := errors.New("no shell")
	i := newTestInstaller(t, isBusy.Load)
	i.restart = func(string, string, string, func()) error { return failure }
	i.setStage(StageReady)
	if err := i.Install(true); !errors.Is(err, failure) || i.State().Stage != StageReady {
		t.Fatalf("now: err=%v state=%+v", err, i.State())
	}
	isBusy.Store(true)
	if err := i.Install(false); err != nil {
		t.Fatal(err)
	}
	if err := i.Install(true); !errors.Is(err, failure) || i.State().Stage != StageWaiting {
		t.Fatalf("now, while it waits: err=%v state=%+v", err, i.State())
	}
	isBusy.Store(false)
	i.work.Wait()
	if i.State().Stage != StageReady {
		t.Fatalf("when done: state=%+v", i.State())
	}
	var failed func()
	i.restart = func(_, _, _ string, whenFailed func()) error { failed = whenFailed; return nil }
	if err := i.Install(true); err != nil || i.State().Stage != StageRestarting {
		t.Fatalf("again: err=%v state=%+v", err, i.State())
	}
	if failed(); i.State().Stage != StageReady {
		t.Fatalf("CubeTrail did not close: state=%+v", i.State())
	}
}

func TestFindApp(t *testing.T) {
	folder, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	create := func(path string) string {
		path = filepath.Join(folder, path)
		if err := errors.Join(os.MkdirAll(filepath.Dir(path), 0o700), os.WriteFile(path, nil, 0o700)); err != nil {
			t.Fatal(err)
		}
		return path
	}
	if got, want := findApp(create("CubeTrail.app/"+helperPath)), filepath.Join(folder, "CubeTrail.app"); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	for _, path := range []string{"bin/ade", "AppTranslocation/x/CubeTrail.app/" + helperPath} {
		if got := findApp(create(path)); got != "" {
			t.Errorf("%s: %q", path, got)
		}
	}
}

// TestSwap runs the real script with programs that stand for the window and the server.
func TestSwap(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the app exists only on the Mac")
	}
	for name, hasNew := range map[string]bool{"new app": true, "the new app is missing": false} {
		t.Run(name, func(t *testing.T) {
			folder := t.TempDir()
			path := func(name string) string { return filepath.Join(folder, name) }
			write := func(app, content string) {
				if err := errors.Join(os.Mkdir(path(app), 0o700), os.WriteFile(filepath.Join(path(app), "name"), []byte(content), 0o600)); err != nil {
					t.Fatal(err)
				}
			}
			write("a.app", "current")
			want := "current"
			if hasNew {
				write("new.app", "new")
				want = "new"
			}
			if err := os.WriteFile(path("open"), []byte("#!/bin/sh\necho \"$1\" > "+path("opened")+"\n"), 0o700); err != nil {
				t.Fatal(err)
			}
			window, server := exec.Command("sleep", "30"), exec.Command("sleep", "1")
			for _, command := range []*exec.Cmd{window, server} {
				if err := command.Start(); err != nil {
					t.Fatal(err)
				}
				go func() { _ = command.Wait() }()
			}
			started := time.Now()
			command := exec.Command("/bin/sh", "-c", swap, "sh", path("a.app"), path("new.app"), path("old.app"), strconv.Itoa(window.Process.Pid), strconv.Itoa(server.Process.Pid))
			command.Env = append(os.Environ(), "PATH="+folder+":"+os.Getenv("PATH"))
			if output, err := command.CombinedOutput(); err != nil {
				t.Fatalf("%v: %s", err, output)
			}
			if time.Since(started) < 500*time.Millisecond {
				t.Error("did not wait for the server")
			}
			if got, _ := os.ReadFile(filepath.Join(path("a.app"), "name")); string(got) != want {
				t.Errorf("app in place: %q, want %q", got, want)
			}
			if _, err := os.Stat(path("opened")); err != nil {
				t.Error("did not open the app again")
			}
		})
	}
}
