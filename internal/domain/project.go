package domain

import "time"

// Project is a folder where agents work. Its ID stays the same when the folder moves.
type Project struct {
	ID  string
	Dir string
	// Memory is where the notes that the whole team shares about this project are kept.
	Memory    string
	CreatedAt time.Time
}
