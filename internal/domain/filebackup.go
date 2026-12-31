package domain

import "io/fs"

// FileBackup is how a file was before an answer changed it.
type FileBackup struct {
	ID   int64
	Dir  string
	Path string
	// Hashes identify the content before and after. Empty means that the file did not exist.
	BeforeHash string
	AfterHash  string
	Content    []byte
	Mode       fs.FileMode
	// HasCopy is false for files that are too large or may hold a secret. They cannot go back.
	HasCopy bool
	// Interrupted means that something else changed the file in the middle of the answer.
	Interrupted bool
}

// UndoOutcome is what happened to a file when the user undid an answer.
type UndoOutcome string

// Outcomes of an undo.
const (
	UndoRestored UndoOutcome = "restored"
	UndoKept     UndoOutcome = "kept"
)

// AnswerChanges sums up the files that an answer changed.
type AnswerChanges struct {
	AnswerID string // The message that the answer is for.
	Files    int
	Restored int
	Kept     int
}
