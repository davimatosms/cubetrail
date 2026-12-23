package events

import (
	"sync"
	"testing"
)

func TestSlowSubscriberIsDroppedWithoutAffectingOthers(t *testing.T) {
	hub := NewHub()
	slow, fast := hub.Subscribe(), hub.Subscribe()
	received := 0
	for range subscriberBuffer + 1 {
		hub.Publish(Event{Type: MessageDelta})
		<-fast.Events
		received++
	}
	if received != subscriberBuffer+1 {
		t.Fatalf("fast subscriber got %d events", received)
	}
	pending := 0
	for range slow.Events { // Ends only because the hub closed the channel.
		pending++
	}
	if pending != subscriberBuffer {
		t.Fatalf("slow subscriber got %d events", pending)
	}
	slow.Cancel()
	fast.Cancel()
}

func TestHubIsSafeUnderConcurrency(t *testing.T) {
	hub := NewHub()
	var group sync.WaitGroup
	for range 8 {
		group.Go(func() {
			for range 200 {
				subscription := hub.Subscribe()
				hub.Publish(Event{Type: MessageDelta})
				subscription.Cancel()
			}
		})
	}
	group.Go(hub.Close)
	group.Wait()
	if _, open := <-hub.Subscribe().Events; open {
		t.Fatal("subscription after close should be closed")
	}
}
