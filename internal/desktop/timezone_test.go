package desktop

import "testing"

func TestTimeZoneRefusesWhatIsNotAName(t *testing.T) {
	t.Setenv("TZ", "America/Sao_Paulo")
	if name, err := TimeZone(); err != nil || name != "America/Sao_Paulo" {
		t.Fatalf("got %q, %v", name, err)
	}
	t.Setenv("TZ", "Local")
	if name, err := TimeZone(); err == nil {
		t.Fatalf("got %q", name)
	}
}
