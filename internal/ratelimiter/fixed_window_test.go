package ratelimiter

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestConcurrentLimit(t *testing.T) {
	limiter := NewFixedWindowRateLimiter(20, time.Minute)
	var allowed atomic.Int32
	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if ok, _ := limiter.Allow("client"); ok {
				allowed.Add(1)
			}
		}()
	}
	wg.Wait()
	if got := allowed.Load(); got != 20 {
		t.Fatalf("allowed %d requests, want 20", got)
	}
}
