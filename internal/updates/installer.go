package updates

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/davimatosms/cubetrail/internal/process"
)

// Stage is how far an update went.
type Stage string

const (
	StageNone        Stage = ""
	StageDownloading Stage = "downloading"
	StageReady       Stage = "ready"
	StageWaiting     Stage = "waiting"    // Restarts when no agent is working.
	StageRestarting  Stage = "restarting" // The swap started, and CubeTrail is about to close.
	StageFailed      Stage = "failed"
)

const (
	downloadTimeout = 30 * time.Minute
	idleInterval    = time.Second
	appSuffix       = ".app"
	helperPath      = "Contents/Helpers/ade"
)

// diskImage is fixed here: an address that came from the site could point anywhere. A test
// build replaces it with -ldflags.
var diskImage = "https://cubetrail.vercel.app/download/CubeTrail.dmg"

var (
	ErrNotReady    = errors.New("there is no update ready to install")
	ErrUnavailable = errors.New("this copy of CubeTrail cannot update itself")
)

// swap waits for the app and its server to close, changes the app and opens it. If CubeTrail
// does not close, or the new app cannot take the place, the current one stays.
const swap = `
app=$1 new=$2 old=$3 window=$4 server=$5 tries=0
kill "$window"
while kill -0 "$window" 2>/dev/null || kill -0 "$server" 2>/dev/null; do
  tries=$((tries + 1))
  [ "$tries" -gt 300 ] && exit 1
  sleep 0.2
done
if mv "$app" "$old"; then mv "$new" "$app" || mv "$old" "$app"; fi
open "$app"
`

// State is what the interface shows about an update.
type State struct {
	Stage Stage `json:"stage"`
	Done  int64 `json:"done"`
	Total int64 `json:"total"`
}

// Installer downloads a release, checks it and changes the app. Nothing happens before the
// user asks.
type Installer struct {
	app     string // Empty when this copy cannot update itself.
	folder  string // For the disk image, inside the data folder.
	isBusy  func() bool
	restart func(app, staged, old string, failed func()) error
	logger  *slog.Logger
	ctx     context.Context
	cancel  context.CancelFunc
	work    sync.WaitGroup

	mu    sync.Mutex
	state State
}

// NewInstaller prepares the updates of the app that is running, and removes what an earlier
// update left behind.
func NewInstaller(dataDir string, isBusy func() bool, logger *slog.Logger) *Installer {
	ctx, cancel := context.WithCancel(context.Background())
	i := &Installer{folder: filepath.Join(dataDir, "updates"), isBusy: isBusy, restart: restartInto, logger: logger, ctx: ctx, cancel: cancel}
	if program, err := os.Executable(); err == nil && runtime.GOOS == "darwin" {
		i.app = findApp(program)
	}
	if i.app != "" {
		i.clean()
	}
	return i
}

// Close stops a download in progress. A swap that already started continues without CubeTrail.
func (i *Installer) Close() {
	i.cancel()
	i.work.Wait()
}

// findApp returns the app that contains the program, when its folder accepts changes. An app
// opened from the disk image, or moved by macOS to a protected place, is refused.
func findApp(program string) string {
	program, err := filepath.EvalSymlinks(program)
	if err != nil {
		return ""
	}
	app, isInside := strings.CutSuffix(program, "/"+helperPath)
	if !isInside || !strings.HasSuffix(app, appSuffix) || strings.Contains(app, "/AppTranslocation/") {
		return ""
	}
	probe, err := os.MkdirTemp(filepath.Dir(app), ".cubetrail-")
	if err != nil {
		return ""
	}
	_ = os.Remove(probe)
	return app
}

// The new and the old app stay beside the current one, because a rename needs the same disk.
func (i *Installer) stagedApp() string { return i.beside("new") }
func (i *Installer) oldApp() string    { return i.beside("old") }
func (i *Installer) beside(name string) string {
	return filepath.Join(filepath.Dir(i.app), "."+strings.TrimSuffix(filepath.Base(i.app), appSuffix)+"-"+name+appSuffix)
}

func (i *Installer) clean() {
	for _, path := range []string{i.folder, i.stagedApp(), i.oldApp()} {
		if err := os.RemoveAll(path); err != nil {
			i.logger.Warn("could not remove the files of an update", "error", err)
		}
	}
}

// CanInstall tells whether this copy can change itself to the release.
func (i *Installer) CanInstall(release Release) bool { return i.app != "" && release.isTrusted() }

// State returns how far the update went.
func (i *Installer) State() State {
	i.mu.Lock()
	defer i.mu.Unlock()
	return i.state
}

func (i *Installer) setStage(stage Stage) {
	i.mu.Lock()
	defer i.mu.Unlock()
	i.state.Stage = stage
}

// Download starts to prepare the release. It does nothing when that already started.
func (i *Installer) Download(release Release) error {
	if !i.CanInstall(release) {
		return ErrUnavailable
	}
	i.mu.Lock()
	defer i.mu.Unlock()
	if i.state.Stage != StageNone && i.state.Stage != StageFailed {
		return nil
	}
	i.state = State{Stage: StageDownloading, Total: release.Size}
	i.work.Go(func() {
		if err := i.prepare(release); err != nil {
			i.logger.Error("could not prepare the update", "version", release.Version, "error", err)
			i.clean()
			i.setStage(StageFailed)
			return
		}
		i.setStage(StageReady)
	})
	return nil
}

// Install restarts CubeTrail into the new version. Unless now is true, it waits for the agents.
// It does nothing when the restart already started.
func (i *Installer) Install(now bool) error {
	i.mu.Lock()
	defer i.mu.Unlock()
	switch {
	case i.state.Stage == StageRestarting:
		return nil
	case i.state.Stage != StageReady && i.state.Stage != StageWaiting:
		return ErrNotReady
	case now || !i.isBusy():
		return i.startRestart()
	case i.state.Stage == StageReady:
		i.state.Stage = StageWaiting
		i.work.Go(i.restartWhenIdle)
	}
	return nil
}

// startRestart needs the lock. The stage changes before the swap starts, because two swaps at
// the same time could leave no app in place. After a failure, the user can try again.
func (i *Installer) startRestart() error {
	before := i.state.Stage
	i.state.Stage = StageRestarting
	err := i.restart(i.app, i.stagedApp(), i.oldApp(), func() {
		i.logger.Error("the swap ended before CubeTrail closed")
		i.setStage(StageReady)
	})
	if err != nil {
		i.state.Stage = before
	}
	return err
}

func (i *Installer) restartWhenIdle() {
	for i.isBusy() {
		select {
		case <-i.ctx.Done():
			return
		case <-time.After(idleInterval):
		}
	}
	i.mu.Lock()
	defer i.mu.Unlock()
	if i.state.Stage != StageWaiting {
		return // The user did not want to wait anymore.
	}
	if err := i.startRestart(); err != nil {
		i.logger.Error("could not restart into the update", "error", err)
		i.state.Stage = StageReady
	}
}

func (i *Installer) prepare(release Release) error {
	ctx, cancel := context.WithTimeout(i.ctx, downloadTimeout)
	defer cancel()
	i.clean()
	if err := os.MkdirAll(i.folder, 0o700); err != nil {
		return err
	}
	image := filepath.Join(i.folder, "CubeTrail.dmg")
	if err := i.download(ctx, release, image); err != nil {
		return err
	}
	return i.unpack(ctx, release, image)
}

func (i *Installer) download(ctx context.Context, release Release, target string) error {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, diskImage, nil)
	if err != nil {
		return err
	}
	request.Header.Set("User-Agent", "CubeTrail")
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return fmt.Errorf("download the update: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("download the update: the site answered %d", response.StatusCode)
	}
	file, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	hash := sha256.New()
	// One byte more than expected is enough to notice a different file.
	size, err := io.Copy(io.MultiWriter(file, hash, progress{i}), io.LimitReader(response.Body, release.Size+1))
	if err = errors.Join(err, file.Close()); err != nil {
		return fmt.Errorf("download the update: %w", err)
	}
	if size != release.Size || hex.EncodeToString(hash.Sum(nil)) != release.SHA256 {
		return errors.New("the downloaded file is not the one that was signed")
	}
	return nil
}

type progress struct{ installer *Installer }

func (p progress) Write(data []byte) (int, error) {
	p.installer.mu.Lock()
	defer p.installer.mu.Unlock()
	p.installer.state.Done += int64(len(data))
	return len(data), nil
}

// unpack copies the app out of the disk image and checks that it is the expected one.
func (i *Installer) unpack(ctx context.Context, release Release, image string) error {
	mount := filepath.Join(i.folder, "image")
	if err := runTool(ctx, "/usr/bin/hdiutil", "attach", "-quiet", "-nobrowse", "-readonly", "-mountpoint", mount, image); err != nil {
		return err
	}
	copyErr := runTool(ctx, "/usr/bin/ditto", filepath.Join(mount, "CubeTrail.app"), i.stagedApp())
	// Also after a cancel, or the disk image would stay open.
	detachErr := runTool(context.WithoutCancel(ctx), "/usr/bin/hdiutil", "detach", "-quiet", "-force", mount)
	if err := errors.Join(copyErr, detachErr); err != nil {
		return err
	}
	if err := runTool(ctx, "/usr/bin/codesign", "--verify", "--deep", "--strict", i.stagedApp()); err != nil {
		return err
	}
	for key, want := range map[string]string{"CFBundleShortVersionString": release.Version, "CFBundleIdentifier": readInfo(ctx, i.app, "CFBundleIdentifier")} {
		if got := readInfo(ctx, i.stagedApp(), key); got == "" || got != want {
			return fmt.Errorf("the new app has %s %q instead of %q", key, got, want)
		}
	}
	return nil
}

func readInfo(ctx context.Context, app, key string) string {
	value, err := exec.CommandContext(ctx, "/usr/bin/plutil", "-extract", key, "raw", "-o", "-", filepath.Join(app, "Contents/Info.plist")).Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(value))
}

func runTool(ctx context.Context, name string, args ...string) error {
	if output, err := exec.CommandContext(ctx, name, args...).CombinedOutput(); err != nil {
		return fmt.Errorf("%s: %w: %s", filepath.Base(name), err, strings.TrimSpace(string(output)))
	}
	return nil
}

// restartInto leaves the swap to a process that outlives CubeTrail. The parent of this server
// is the window of the app. It calls failed when the swap gives up and CubeTrail is still open.
func restartInto(app, staged, old string, failed func()) error {
	command := exec.Command("/bin/sh", "-c", swap, "sh", app, staged, old, strconv.Itoa(os.Getppid()), strconv.Itoa(os.Getpid()))
	process.Detach(command)
	if err := command.Start(); err != nil {
		return err
	}
	// Close does not wait for this: the swap only ends after CubeTrail closes.
	go func() {
		_ = command.Wait()
		failed()
	}()
	return nil
}
