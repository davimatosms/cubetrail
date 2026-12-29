package tools

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/davimatosms/cubetrail/internal/git"
)

// Sandbox confines commands with the sandbox of macOS: they write only in the project, in
// temporary folders and in a cache of their own, do not read the folders that hold secrets
// and do not reach other programs. The network stays open, because installing packages needs it.
//
// shortcut: other systems have no confinement yet, add Landlock when CubeTrail runs on Linux.
type Sandbox struct {
	Home     string
	DataDir  string // Where CubeTrail keeps its data. Commands do not read it.
	CacheDir string // Package managers download here instead of the user's folders.
}

const sandboxProgram = "/usr/bin/sandbox-exec"

// NewSandbox prepares the confinement for this user.
func NewSandbox(dataDir string) (Sandbox, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return Sandbox{}, err
	}
	cache, err := os.UserCacheDir()
	if err != nil {
		return Sandbox{}, err
	}
	cache = filepath.Join(cache, "CubeTrail", "commands")
	if err := os.MkdirAll(cache, 0o700); err != nil {
		return Sandbox{}, err
	}
	sandbox := Sandbox{Home: home, DataDir: dataDir, CacheDir: cache}
	// The system compares real paths, so a link in any of them would open a hole.
	for _, path := range []*string{&sandbox.Home, &sandbox.DataDir, &sandbox.CacheDir} {
		if *path, err = filepath.EvalSymlinks(*path); err != nil {
			return Sandbox{}, err
		}
	}
	return sandbox, nil
}

// Protects says whether commands in the folder are confined. A project that contains the whole
// home folder leaves nothing to protect.
func (s Sandbox) Protects(dir string) bool {
	return runtime.GOOS == "darwin" && !isInside(s.Home, dir)
}

// wrap returns the program and the arguments that run a shell command confined to dir.
func (s Sandbox) wrap(ctx context.Context, dir, command string) (string, []string, error) {
	dir, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return "", nil, err
	}
	return sandboxProgram, []string{"-p", s.profile(ctx, dir), "/bin/sh", "-c", command}, nil
}

// secretFolders, inside the home folder, are neither read nor written.
var secretFolders = []string{
	".ssh", ".gnupg", ".aws", ".azure", ".kube", ".docker", ".config/gcloud", ".config/gh", ".netrc", ".git-credentials", ".npmrc", ".pypirc",
	".claude", ".claude.json", ".codex", ".password-store",
	"Library/Keychains", "Library/Cookies", "Library/Mail", "Library/Messages", "Library/Safari",
	"Library/Application Support/Google/Chrome", "Library/Application Support/Firefox", "Library/Application Support/BraveSoftware", "Library/Application Support/Arc",
}

// systemServices are the only ones a command talks to. Any other could act in its place, outside
// the sandbox: open programs, change preferences or read the Keychain.
var systemServices = []string{
	"com.apple.trustd", "com.apple.trustd.agent", // Certificates.
	"com.apple.SystemConfiguration.configd", "com.apple.SystemConfiguration.DNSConfiguration", "com.apple.networkd",
	"com.apple.system.opendirectoryd.libinfo", "com.apple.system.opendirectoryd.membership", // Names of users and groups.
	"com.apple.system.notification_center", "com.apple.system.logger", "com.apple.logd",
}

// profile writes the rules. When two of them apply, the last one wins.
func (s Sandbox) profile(ctx context.Context, dir string) string {
	writable := []string{dir, s.CacheDir, "/private/tmp"}
	if temporary, err := filepath.EvalSymlinks(os.TempDir()); err == nil {
		writable = append(writable, temporary)
	}
	repository := repositoryDir(ctx, dir)
	if repository != "" {
		writable = append(writable, repository)
	}

	var secrets []string
	for _, folder := range secretFolders {
		secrets = append(secrets, filepath.Join(s.Home, folder))
	}
	secrets = append(secrets, s.DataDir)

	rules := []string{
		"(version 1)", "(allow default)",
		"(deny file-write*)",
		"(allow file-write* " + paths("subpath", writable) + ` (subpath "/dev/fd") ` + paths("literal", []string{"/dev/null", "/dev/zero", "/dev/tty", "/dev/dtracehelper"}) + ")",
		"(deny file-read* file-write* " + paths("subpath", secrets) + ")",
	}
	if isInside(dir, s.DataDir) { // The folder of an agent with a worktree of its own.
		// Git checks that each folder above it exists. Metadata does not show what is inside them.
		var parents []string
		for parent := filepath.Dir(dir); isInside(parent, s.DataDir); parent = filepath.Dir(parent) {
			parents = append(parents, parent)
		}
		rules = append(rules, "(allow file-read* file-write* "+paths("subpath", []string{dir})+")",
			"(allow file-read-metadata "+paths("literal", parents)+")")
	}
	rules = append(rules, "(deny file-write* "+paths("literal", []string{filepath.Join(dir, ".git")})+")")
	if repository != "" {
		// Git runs programs named here, and the next git command may be typed by the user.
		rules = append(rules, "(deny file-write* (require-all "+paths("subpath", []string{repository})+
			` (regex #"/([hH][oO][oO][kK][sS]|[cC][oO][nN][fF][iI][gG](\.[wW][oO][rR][kK][tT][rR][eE][eE])?)(/|$)")`+
			" (require-not "+paths("subpath", []string{filepath.Join(repository, "refs")})+")"+
			" (require-not "+paths("subpath", []string{filepath.Join(repository, "logs")})+")))",
			"(deny file-write* "+paths("literal", []string{repository})+")")
	}
	rules = append(rules,
		"(deny mach-lookup)", "(allow mach-lookup "+paths("global-name", systemServices)+")",
		"(deny appleevent-send)", "(deny job-creation)",
		"(deny signal)", "(allow signal (target same-sandbox))",
		// Programs such as Docker and the SSH agent take orders through local sockets.
		"(deny network-outbound (remote unix-socket))",
		"(allow network-outbound "+paths("literal", []string{"/private/var/run/mDNSResponder"})+" "+paths("subpath", []string{dir})+")",
	)
	return strings.Join(rules, "\n")
}

// environment sends the downloads of package managers to the cache of the sandbox.
func (s Sandbox) environment() []string {
	var variables []string
	for name, folder := range map[string]string{
		"GOCACHE": "go-build", "GOMODCACHE": "go-mod", "CARGO_HOME": "cargo", "GRADLE_USER_HOME": "gradle",
		"npm_config_cache": "npm", "npm_config_store_dir": "pnpm", "YARN_CACHE_FOLDER": "yarn", "BUN_INSTALL_CACHE_DIR": "bun",
		"PIP_CACHE_DIR": "pip", "UV_CACHE_DIR": "uv", "XDG_CACHE_HOME": "xdg", "CLANG_MODULE_CACHE_PATH": "clang",
		"npm_config_userconfig": "npmrc", // The user's file may hold a token, and npm stops if it cannot read it.
	} {
		variables = append(variables, name+"="+filepath.Join(s.CacheDir, folder))
	}
	return variables
}

// repositoryDir is where git keeps the history, which for a worktree is outside of it.
func repositoryDir(ctx context.Context, dir string) string {
	output, err := git.Run(ctx, dir, "rev-parse", "--path-format=absolute", "--git-common-dir")
	if err != nil {
		return "" // Not a repository.
	}
	path, err := filepath.EvalSymlinks(strings.TrimSpace(output))
	if err != nil {
		return ""
	}
	return path
}

func isInside(path, folder string) bool {
	return path == folder || strings.HasPrefix(path, strings.TrimSuffix(folder, "/")+"/")
}

// paths writes one filter for each value.
func paths(filter string, values []string) string {
	quote := strings.NewReplacer(`\`, `\\`, `"`, `\"`)
	filters := make([]string, len(values))
	for index, value := range values {
		filters[index] = "(" + filter + ` "` + quote.Replace(value) + `")`
	}
	return strings.Join(filters, " ")
}
