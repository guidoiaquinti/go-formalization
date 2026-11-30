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

type timerMethodFixture struct {
	Phase    int
	Duration int64
	Want     string
}

const initialInterval = 3 * time.Nanosecond

func TestGoLeanTimerMethods(t *testing.T) {
	t.Setenv("GODEBUG", "asynctimerchan=0")
	file, err := os.Open(os.Getenv("GOLEAN_TIME_TIMER_METHODS"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	decoder := gob.NewDecoder(file)
	for i := 0; ; i++ {
		var c timerMethodFixture
		if err := decoder.Decode(&c); err != nil {
			if err == io.EOF && i > 0 {
				t.Logf("%d pinned Go rows, each exercising four timer methods", i)
				return
			}
			t.Fatal(err)
		}
		d := time.Duration(c.Duration)
		got := strings.Join([]string{
			inBubble(t, func() string {
				timer := prepareTimer(c.Phase)
				active := timer.Stop()
				return fmt.Sprintf("%t,%s", active, probe(timer.C, initialInterval+1))
			}),
			inBubble(t, func() string {
				timer := prepareTimer(c.Phase)
				active := timer.Reset(d)
				event, open := <-timer.C
				if !open {
					return "closed"
				}
				return fmt.Sprintf("%t,%d,%s", active, event.UnixNano(), probe(timer.C, max(0, d)+initialInterval+1))
			}),
			inBubble(t, func() string {
				ticker := prepareTicker(c.Phase)
				ticker.Stop()
				if ticker.C == nil {
					return "nil"
				}
				return probe(ticker.C, initialInterval+1)
			}),
			inBubble(t, func() string {
				ticker := prepareTicker(c.Phase)
				ticker.Reset(d)
				first, firstOpen := <-ticker.C
				second, secondOpen := <-ticker.C
				if !firstOpen || !secondOpen {
					return "closed"
				}
				return fmt.Sprintf("%d,%d", first.UnixNano(), second.UnixNano())
			}),
		}, "|")
		if got != c.Want {
			t.Fatalf("row %d, phase %d, interval %d: Go %q, oracle %q", i, c.Phase, c.Duration, got, c.Want)
		}
	}
}

func prepareTimer(phase int) *time.Timer {
	if phase == 0 {
		return new(time.Timer)
	}
	timer := time.NewTimer(initialInterval)
	prepare(phase, timer.C, func() { timer.Stop() })
	return timer
}

func prepareTicker(phase int) *time.Ticker {
	if phase == 0 {
		return new(time.Ticker)
	}
	ticker := time.NewTicker(initialInterval)
	prepare(phase, ticker.C, ticker.Stop)
	return ticker
}

func prepare(phase int, channel <-chan time.Time, stop func()) {
	switch phase {
	case 2:
		time.Sleep(initialInterval + 1)
	case 3:
		stop()
	case 4:
		<-channel
	}
}

func probe(channel <-chan time.Time, delay time.Duration) string {
	time.Sleep(delay)
	select {
	case event, open := <-channel:
		if !open {
			return "closed"
		}
		return fmt.Sprintf("unexpected:%d", event.UnixNano())
	default:
		return "idle"
	}
}

func inBubble(t *testing.T, action func() string) (result string) {
	synctest.Test(t, func(*testing.T) {
		defer func() {
			if failure := recover(); failure != nil {
				message, ok := failure.(string)
				if !ok {
					panic(failure)
				}
				result = "panic:" + message
			}
		}()
		result = action()
	})
	return result
}
