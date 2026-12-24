package tools

// Builtin returns the tools that every agent has.
func Builtin(memories MemoryStore, sandbox Sandbox) []Tool {
	return []Tool{ReadFile{}, ListFolder{}, SearchFiles{}, WriteFile{}, EditFile{}, RunCommand{Sandbox: sandbox}, GitStatus{}, GitDiff{}, GitCommit{}, GitPush{}, SaveMemory{Store: memories}}
}
