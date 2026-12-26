package claudecode

import (
	"fmt"
	"testing"
	"time"
)

func TestUsageComesWithTheAnswer(t *testing.T) {
	client := newFakeClient(t, "normal")
	if usage := client.Usage(); usage.UpdatedAt != nil {
		t.Fatalf("got %+v before any answer", usage)
	}
	if err := client.RunLoop(t.Context(), testRequest, 5, &recorder{}); err != nil {
		t.Fatal(err)
	}
	usage := client.Usage()
	if usage.UpdatedAt == nil || usage.FiveHours == nil || usage.FiveHours.UsedPercent != 14 || usage.Week == nil || usage.Week.UsedPercent != 34 {
		t.Fatalf("got %+v", usage)
	}
}

func TestUsageIgnoresWhatItCannotTrust(t *testing.T) {
	client := &Client{}
	for _, info := range []string{``, `[]`, `{}`, `{"unifiedWindows":{"five_hour":{"utilization":"much"}}}`, `{"unifiedWindows":{"five_hour":{"utilization":0.5}}}`} {
		if client.recordUsage([]byte(info)); client.Usage().UpdatedAt != nil {
			t.Errorf("accepted %q", info)
		}
	}
	client.recordUsage(fmt.Appendf(nil, `{"unifiedWindows":{"five_hour":{"utilization":0.9,"resetsAt":%d},"seven_day":{"utilization":0.2,"resetsAt":%d}}}`, time.Now().Add(-time.Minute).Unix(), time.Now().Add(time.Hour).Unix()))
	if usage := client.Usage(); usage.FiveHours != nil || usage.Week == nil {
		t.Errorf("the limit that has reset is still there: %+v", usage)
	}
}
