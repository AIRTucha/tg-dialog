package utils

import (
	"sync"
	"sync/atomic"
	"testing"
)

// TestConcurrentPubSub ensures that publishing and subscribing concurrently
// does not result in race conditions and that all listeners are registered.
func TestConcurrentPubSub(t *testing.T) {
	ps := NewPubSub[int]()

	const subs = 100
	const pubs = 100

	var start sync.WaitGroup
	start.Add(1)

	var wg sync.WaitGroup
	var counter atomic.Int64

	for i := 0; i < subs; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			start.Wait()
			ps.Sub(func(v int) {
				counter.Add(int64(v))
			})
		}()
	}

	for i := 0; i < pubs; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			start.Wait()
			ps.Pub(1)
		}()
	}

	start.Done()
	wg.Wait()

	ps.mu.RLock()
	listeners := len(ps.listenerList)
	ps.mu.RUnlock()
	if listeners != subs {
		t.Fatalf("expected %d listeners, got %d", subs, listeners)
	}

	before := counter.Load()
	ps.Pub(1)
	after := counter.Load()
	if after-before != int64(listeners) {
		t.Fatalf("expected %d callbacks, got %d", listeners, after-before)
	}
}

// TestConcurrentPubs ensures that multiple publishers can publish concurrently
// without race conditions.
func TestConcurrentPubs(t *testing.T) {
	ps := NewPubSub[int]()

	var counter atomic.Int64
	ps.Sub(func(v int) {
		counter.Add(int64(v))
	})

	const pubs = 100
	var start sync.WaitGroup
	start.Add(1)
	var wg sync.WaitGroup

	for i := 0; i < pubs; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			start.Wait()
			ps.Pub(1)
		}()
	}

	start.Done()
	wg.Wait()

	if counter.Load() != pubs {
		t.Fatalf("expected %d publications, got %d", pubs, counter.Load())
	}
}
