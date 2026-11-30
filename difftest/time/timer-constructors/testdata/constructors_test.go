package time_test

import (
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

type fixture struct {
	Duration time.Duration
	Delay    time.Duration
	Want     string
}

func TestGoLeanTimerConstructors(t *testing.T) {
	t.Setenv("GODEBUG", "asynctimerchan=0")
	file, err := os.Open(os.Getenv("GOLEAN_TIME_TIMER_CONSTRUCTORS"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	decoder := gob.NewDecoder(file)
	for i := 0; ; i++ {
		var c fixture
		if err := decoder.Decode(&c); err != nil {
			if err == io.EOF && i > 0 {
				t.Logf("%d pinned Go rows, each covering four timer constructors", i)
				return
			}
			t.Fatal(err)
		}
		got := strings.Join([]string{
			observeOneShot(t, c, func(d time.Duration) <-chan time.Time { return time.NewTimer(d).C }),
			observeOneShot(t, c, time.After),
			observeTicker(t, c.Duration, func(d time.Duration) <-chan time.Time { return time.NewTicker(d).C }),
			observeTicker(t, c.Duration, time.Tick),
		}, "|")
		if got != c.Want {
			t.Fatalf("row %d, duration %v, delay %v: Go %q, oracle %q", i, c.Duration, c.Delay, got, c.Want)
		}
	}
}

func observeOneShot(t *testing.T, c fixture, create func(time.Duration) <-chan time.Time) (result string) {
	synctest.Test(t, func(_ *testing.T) {
		channel := create(c.Duration)
		if channel == nil {
			result = "nil"
			return
		}
		time.Sleep(c.Delay)
		first := <-channel
		result = fmt.Sprintf("%d:%d", cap(channel), first.UnixNano())
		time.Sleep(max(c.Duration, 0) + 1)
		select {
		case value, open := <-channel:
			if open {
				result += fmt.Sprintf(",%d", value.UnixNano())
			} else {
				result += ",closed"
			}
		default:
		}
	})
	return result
}

func observeTicker(t *testing.T, duration time.Duration, create func(time.Duration) <-chan time.Time) (result string) {
	synctest.Test(t, func(_ *testing.T) {
		defer func() {
			if failure := recover(); failure != nil {
				if failure != "non-positive interval for NewTicker" {
					panic(failure)
				}
				result = "panic"
			}
		}()
		channel := create(duration)
		if channel == nil {
			result = "nil"
			return
		}
		if duration <= 0 {
			result = "unexpected ticker"
			return
		}
		first, second := <-channel, <-channel
		result = fmt.Sprintf("%d:%d,%d", cap(channel), first.UnixNano(), second.UnixNano())
	})
	return result
}
