package tools

import "github.com/davimatosms/cubetrail/internal/webpage"

// Builtin returns the tools that every agent has.
func Builtin(memories MemoryStore, sandbox Sandbox, background *BackgroundCommands, engines ...NamedEngine) []Tool {
	return []Tool{ReadFile{}, ListFolder{}, SearchFiles{}, WriteFile{}, EditFile{}, RunCommand{Sandbox: sandbox, Background: background}, ReadBackground{Commands: background}, StopBackground{Commands: background}, GitStatus{}, GitDiff{}, GitCommit{}, GitPush{}, SaveMemory{Store: memories}, ForgetMemory{Store: memories}, ReadPage{Pages: webpage.Reader{}}, SearchWeb{Engines: engines}}
}
