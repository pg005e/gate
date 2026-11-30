package clock_test

import (
	"sync"
	"testing"
	"time"

	"github.com/pg005e/gate/internal/clock"
)

func TestFake_AdvanceFiresWaiters(t *testing.T) {
	t0 := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	f := clock.NewFake(t0)

	one := f.After(time.Second)
	five := f.After(5 * time.Second)

	f.Advance(2 * time.Second)

	select {
	case got := <-one:
		if want := t0.Add(time.Second); !got.Equal(want) {
			t.Fatalf("1s waiter delivered %v, want %v", got, want)
		}
	default:
		t.Fatal("1s waiter did not fire after advancing 2s")
	}

	select {
	case got := <-five:
		t.Fatalf("5s waiter fired early at %v", got)
	default:
	}

	f.Advance(3 * time.Second)

	select {
	case got := <-five:
		if want := t0.Add(5 * time.Second); !got.Equal(want) {
			t.Fatalf("5s waiter delivered %v, want %v", got, want)
		}
	default:
		t.Fatal("5s waiter did not fire after advancing 5s total")
	}
}

func TestFake_AfterNonPositiveFiresImmediately(t *testing.T) {
	t0 := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	f := clock.NewFake(t0)

	for _, d := range []time.Duration{0, -time.Second} {
		select {
		case got := <-f.After(d):
			if !got.Equal(t0) {
				t.Fatalf("After(%v) delivered %v, want %v", d, got, t0)
			}
		default:
			t.Fatalf("After(%v) did not fire immediately", d)
		}
	}
}

func TestFake_NowTracksAdvance(t *testing.T) {
	t0 := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	f := clock.NewFake(t0)

	if got := f.Now(); !got.Equal(t0) {
		t.Fatalf("Now() = %v, want %v", got, t0)
	}
	f.Advance(90 * time.Second)
	if got, want := f.Now(), t0.Add(90*time.Second); !got.Equal(want) {
		t.Fatalf("Now() = %v, want %v", got, want)
	}
}

// TestFake_ConcurrentRegistration is run under -race: many goroutines
// registering waiters must not race or lose any of them.
func TestFake_ConcurrentRegistration(t *testing.T) {
	t0 := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	f := clock.NewFake(t0)

	const n = 100
	chans := make([]<-chan time.Time, n)
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			chans[i] = f.After(time.Duration(i+1) * time.Millisecond)
		}(i)
	}
	wg.Wait()
	f.Advance(time.Hour)

	for i, ch := range chans {
		if ch == nil {
			t.Fatalf("waiter %d channel is nil", i)
		}
		select {
		case <-ch:
		default:
			t.Fatalf("waiter %d did not fire", i)
		}
	}
}
