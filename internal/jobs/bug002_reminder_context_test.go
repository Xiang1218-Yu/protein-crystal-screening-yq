package jobs

import (
	"context"
	"io"
	"log"
	"testing"
	"time"

	"protein-crystal-screening-yq/internal/service"
)

func TestBug002ReminderContextStopsAfterCancel(t *testing.T) {
	reminder := &Reminder{
		runtime:  service.NewRuntime(service.Policy{}),
		interval: time.Millisecond,
		logger:   log.New(io.Discard, "", 0),
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		reminder.Run(ctx)
		close(done)
	}()
	cancel()
	select {
	case <-done:
	case <-time.After(80 * time.Millisecond):
		t.Fatal("reminder did not stop after its context was cancelled")
	}
}

func TestBug002ReminderContextClampsFastPolling(t *testing.T) {
	reminder := NewReminder(nil, time.Millisecond, log.New(io.Discard, "", 0))
	if reminder.interval != time.Second {
		t.Fatalf("interval = %s, want one second safety floor", reminder.interval)
	}
}
