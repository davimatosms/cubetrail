package domain

import "crypto/rand"

// NewID returns an unguessable identifier that is safe in URLs and file names.
func NewID() string { return rand.Text() }
