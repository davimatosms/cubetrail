package desktop

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

var defaultTimeZone = windows.NewLazySystemDLL("icu.dll").NewProc("ucal_getDefaultTimeZone")

// systemTimeZone asks the ICU library of Windows, because Windows itself has other names for the
// zones. It returns an empty name when it does not find one, as in versions without the library.
func systemTimeZone() string {
	if defaultTimeZone.Find() != nil {
		return ""
	}
	var name [128]uint16
	var status int32
	_, _, _ = defaultTimeZone.Call(uintptr(unsafe.Pointer(&name[0])), uintptr(len(name)), uintptr(unsafe.Pointer(&status)))
	if status > 0 { // Negative values are only warnings.
		return ""
	}
	return windows.UTF16ToString(name[:])
}
