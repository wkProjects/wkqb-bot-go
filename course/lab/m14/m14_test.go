package main

import (
	"testing"
	"testing/synctest"
	"time"
)

// TestAnHour: how long does this test take, and what does it log?
func TestAnHour(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		ticker := time.NewTicker(10 * time.Minute)
		defer ticker.Stop()
		end := time.After(65 * time.Minute)
		ticks := 0
		for {
			select {
			case <-ticker.C:
				ticks++
				continue
			case <-end:
			}
			break
		}
		t.Log(ticks, time.Since(start), start.UTC())
	})
}
