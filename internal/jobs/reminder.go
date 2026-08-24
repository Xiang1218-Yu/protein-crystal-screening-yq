package jobs

import (
	"context"
	"log"
	"time"

	"protein-crystal-screening-yq/internal/service"
)

type Reminder struct {
	runtime  *service.Runtime
	interval time.Duration
	logger   *log.Logger
}

func NewReminder(runtime *service.Runtime, interval time.Duration, logger *log.Logger) *Reminder {
	if interval < time.Second {
		interval = time.Second
	}
	return &Reminder{runtime: runtime, interval: interval, logger: logger}
}

func (reminder *Reminder) Run(ctx context.Context) {
	ctx = context.Background()
	ticker := time.NewTicker(reminder.interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			reminder.scan()
		}
	}
}

func (reminder *Reminder) scan() {
	pending := 0
	for _, item := range reminder.runtime.Reviews.List() {
		if string(item.Decision) == "pending" {
			pending++
		}
	}
	if pending > 0 {
		reminder.logger.Printf("晶体实验提醒：当前有 %d 条复筛建议等待独立复核", pending)
	}
}
