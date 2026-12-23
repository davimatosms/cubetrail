package tools

// Builtin returns the tools that every agent has.
func Builtin(memories MemoryStore) []Tool {
	return []Tool{ReadFile{}, ListFolder{}, SearchFiles{}, WriteFile{}, EditFile{}, RunCommand{}, GitStatus{}, GitDiff{}, GitCommit{}, GitPush{}, SaveMemory{Store: memories}}
}
