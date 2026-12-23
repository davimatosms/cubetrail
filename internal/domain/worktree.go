package domain

import "time"

// Worktree is the isolated copy of a project where the agents of one thread work.
type Worktree struct {
	ThreadID   string
	ProjectDir string
	// Subdir is the project folder inside the repository. Empty when it is the root.
	Subdir    string
	Branch    string
	CreatedAt time.Time
}
