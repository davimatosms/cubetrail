package tools

import "testing"

// makePipe does nothing, because Windows has no pipes in folders. The path is then a missing file.
func makePipe(*testing.T, string) {}
