package main

import (
	"context"
	"github.com/go-telegram/bot"
	"log"
	"time"
)

func startScheduler(ctx context.Context, svc *SeriesService, b *bot.Bot) {
	go func() {
		for {
			next := nextScheduledTime(time.Now())
			wait := time.Until(next)
			if wait < 0 {
				wait = 0
			}

			select {
			case <-time.After(wait):
				start := time.Now()
				log.Printf("[Scheduler] Starting scheduled check at %s", start.Format("15:04:05"))
				_ = svc.CheckAllSeries(ctx, b)
				log.Printf("[Scheduler] Finished scheduled check. Duration: %s", time.Since(start))
			case <-ctx.Done():
				return
			}
		}
	}()
}

func nextScheduledTime(now time.Time) time.Time {
	hours := []int{11, 12, 17, 21}
	year, month, day := now.Date()
	loc := now.Location()

	for _, h := range hours {
		t := time.Date(year, month, day, h, 0, 0, 0, loc)
		if t.After(now) {
			return t
		}
	}

	dayTime := time.Date(year, month, day, hours[0], 0, 0, 0, loc)
	return dayTime.Add(24 * time.Hour)
}
