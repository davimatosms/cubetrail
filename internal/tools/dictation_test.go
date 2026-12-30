package tools

import (
	"net"
	"os"
	"path/filepath"
	"testing"
)

// What a person dictates passes through a socket beside the helper that owns the microphone.
func TestProtectedCommandKeepsAwayFromDictation(t *testing.T) {
	requireDarwin(t)
	home, err := os.MkdirTemp("/private/tmp", "ct") // The path of a socket must be short.
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(home) })
	folder := filepath.Join(home, "data", "dictation")
	if err := os.MkdirAll(folder, 0o700); err != nil {
		t.Fatal(err)
	}
	socket := filepath.Join(folder, "s")
	listener, err := net.Listen("unix", socket)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = listener.Close() })
	if err := os.WriteFile(filepath.Join(folder, "helper"), []byte("#!/bin/sh\necho ran\n"), 0o700); err != nil {
		t.Fatal(err)
	}

	command, scope := protectedCommand(t), newProject(t, map[string]string{"a.txt": ""})
	command.Sandbox.Home, command.Sandbox.DataDir = home, filepath.Join(home, "data")
	for _, text := range []string{
		"/usr/bin/nc -w 1 -U " + socket + " < /dev/null",
		"rm " + socket,
		"mv " + folder + " " + folder + "2",
		"ls " + folder,
		folder + "/helper",
	} {
		if output, err := runApproved(t, command, scope, text); err == nil {
			t.Errorf("%s: allowed, output %q", text, output)
		}
	}
}
