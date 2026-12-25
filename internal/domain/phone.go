package domain

import "time"

// Phone is a device that the user paired. It talks and answers approvals, and changes nothing else.
type Phone struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
}
