package desktop

import (
	"slices"
	"testing"
)

func TestNotificationTextIsNeverPartOfTheScript(t *testing.T) {
	text := `" & (do shell script "id") & "`
	for _, system := range []string{"darwin", "linux"} {
		_, args := notificationCommand(system, "CubeTrail", text)
		separator := slices.Index(args, "--")
		if separator < 0 || !slices.Equal(args[separator+1:], []string{"CubeTrail", text}) {
			t.Errorf("%s: got %q", system, args)
		}
	}
}
