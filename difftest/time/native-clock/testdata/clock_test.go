package time_test

import (
	"encoding/gob"
	"io"
	"os"
	"os/signal"
	"syscall"
	"testing"
	"testing/synctest"
	"time"
)

func TestGoLeanNativeClock(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_TIME_NATIVE_CLOCK"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(f)
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, syscall.SIGCHLD)
	defer signal.Stop(signals)
	for i := 0; ; i++ {
		var c struct {
			Mode  int
			Delay int64
			Want  string
		}
		if err := dec.Decode(&c); err == io.EOF && i > 0 {
			t.Logf("%d native clock and interrupt receipts", i)
			return
		} else if err != nil {
			t.Fatal(err)
		}

		var got string
		switch c.Mode {
		case 0:
			got, _, _ = nativeClockObservation(t)
		case 1:
			beforeMono := time.GoLeanNativeMonotonic()
			var firstMono, lastMono int64
			synctest.Test(t, func(t *testing.T) {
				time.Sleep(time.Duration(c.Delay))
				if got := time.Now().UnixNano(); got != 946684800000000000+c.Delay {
					t.Fatalf("fake clock advanced to %d", got)
				}
				got, firstMono, lastMono = nativeClockObservation(t)
			})
			afterMono := time.GoLeanNativeMonotonic()
			if firstMono < beforeMono || lastMono > afterMono {
				t.Fatalf("legacy monotonic samples %d, %d escaped the host window %d, %d", firstMono, lastMono, beforeMono, afterMono)
			}
		case 2:
			select {
			case s := <-signals:
				t.Fatalf("unexpected signal before interrupt: %v", s)
			default:
			}
			time.GoLeanInterrupt()
			select {
			case s := <-signals:
				if s != syscall.SIGCHLD {
					t.Fatalf("received signal %v", s)
				}
				got = "sigchld"
			case <-time.After(3 * time.Second):
				got = "none"
			}
		default:
			t.Fatalf("unexpected mode %d", c.Mode)
		}
		if got != c.Want {
			t.Fatalf("row %d, mode %d: Go %q, Lean %q", i, c.Mode, got, c.Want)
		}
	}
}

func wallNanos(t *testing.T) int64 {
	t.Helper()
	var tv syscall.Timeval
	if err := syscall.Gettimeofday(&tv); err != nil {
		t.Fatal(err)
	}
	return int64(tv.Sec)*1000000000 + int64(tv.Usec)*1000
}

func nativeClockObservation(t *testing.T) (string, int64, int64) {
	t.Helper()
	before := wallNanos(t)
	firstSec, firstNS, firstMono := time.GoLeanNow()
	lastSec, lastNS, lastMono := time.GoLeanNow()
	after := wallNanos(t)
	if firstNS < 0 || firstNS >= 1000000000 || lastNS < 0 || lastNS >= 1000000000 {
		t.Fatal("legacy clock returned an unnormalized subsecond word")
	}
	if firstMono <= 0 || lastMono < firstMono {
		t.Fatalf("legacy monotonic lane is nonpositive or went backwards: %d, %d", firstMono, lastMono)
	}
	first := firstSec*1000000000 + int64(firstNS)
	last := lastSec*1000000000 + int64(lastNS)
	// Compare the host wall clocks at the coarser microsecond granularity.
	if first < before-1000 || first > after+1000 || last < before-1000 || last > after+1000 {
		return "outside-wall-window", firstMono, lastMono
	}
	return "real", firstMono, lastMono
}
