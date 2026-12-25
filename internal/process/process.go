// Package process hides what each system does differently with programs and files in use.
package process

import "errors"

// ErrLocked means that another process holds the file.
var ErrLocked = errors.New("the file is in use by another process")
