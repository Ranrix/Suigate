package cache

import (
	"sync"
	"sync/atomic"
	"testing"
)

func TestCaptchaCanOnlyBeConsumedOnce(t *testing.T) {
	store := &CaptchaStore{}
	if err := store.Set("one-time", "12345"); err != nil {
		t.Fatal(err)
	}
	var successes atomic.Int32
	var wg sync.WaitGroup
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if store.Verify("one-time", "12345", true) {
				successes.Add(1)
			}
		}()
	}
	wg.Wait()
	if successes.Load() != 1 {
		t.Fatalf("captcha verified %d times, want exactly once", successes.Load())
	}
}
