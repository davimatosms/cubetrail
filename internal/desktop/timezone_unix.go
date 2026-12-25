//go:build !windows

package desktop

import (
	"os"
	"strings"
)

// systemTimeZone returns an empty name when it does not find one.
func systemTimeZone() string {
	target, _ := os.Readlink("/etc/localtime")
	_, name, _ := strings.Cut(target, "zoneinfo/")
	return name
}
