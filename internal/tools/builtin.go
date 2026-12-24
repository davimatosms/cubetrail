package tools

// Builtin returns the tools that every agent has.
func Builtin(memories MemoryStore, sandbox Sandbox, background *BackgroundCommands) []Tool {
	return []Tool{ReadFile{}, ListFolder{}, SearchFiles{}, WriteFile{}, EditFile{}, RunCommand{Sandbox: sandbox, Background: background}, ReadBackground{Commands: background}, StopBackground{Commands: background}, GitStatus{}, GitDiff{}, GitCommit{}, GitPush{}, SaveMemory{Store: memories}, ForgetMemory{Store: memories}}
}
