package time_test

import (
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

type runtimeTimerFixture struct {
	Phase, First, Replacement, Period, Argument, Channel int
	Want                                                 string
}

func TestGoLeanRuntimeTimers(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_TIME_RUNTIME_TIMERS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(f)
	for i := 0; ; i++ {
		var c runtimeTimerFixture
		if err := dec.Decode(&c); err == io.EOF && i > 0 {
			t.Logf("%d pinned runtime timer cases", i)
			return
		} else if err != nil {
			t.Fatal(err)
		}
		var channelReceipt int
		if c.Channel != 0 {
			channel := make(chan time.Time, c.Channel-1)
			other := make(chan time.Time, c.Channel-1)
			pointer := time.GoLeanRuntimeTimerSync(channel)
			if pointer != nil && uintptr(pointer) == reflect.ValueOf(channel).Pointer() &&
				time.GoLeanRuntimeTimerSync(other) != pointer {
				channelReceipt = c.Channel
			}
			runtime.KeepAlive(channel)
			runtime.KeepAlive(other)
		} else if time.GoLeanRuntimeTimerSync(nil) != nil {
			t.Fatal("nil channel yielded a nonnil pointer")
		}
		got := fmt.Sprintf("%d|%s|%s|%s", channelReceipt,
			newRuntimeTimerReceipt(t, c), stopRuntimeTimerReceipt(t, c), resetRuntimeTimerReceipt(t, c))
		if got != c.Want {
			t.Fatalf("row %d %+v: Go %q, Lean %q", i, c, got, c.Want)
		}
	}
}

type runtimeTimerEvent struct {
	value any
	seq   uintptr
	delay int64
	at    time.Duration
}

func runtimeTimerCallback(base time.Time, events chan<- runtimeTimerEvent) func(any, uintptr, int64) {
	return func(value any, seq uintptr, delay int64) {
		events <- runtimeTimerEvent{value, seq, delay, time.Since(base)}
	}
}

func observeRuntimeTimer(t *testing.T, events <-chan runtimeTimerEvent, value *int, first, period int) string {
	t.Helper()
	horizon := first + 1
	if period > 0 {
		horizon += period
	}
	time.Sleep(time.Duration(horizon))
	synctest.Wait()
	var parts []string
	for len(events) != 0 {
		event := <-events
		if event.value != value {
			t.Fatal("callback argument identity changed")
		}
		parts = append(parts, fmt.Sprintf("%d:%d:%d:%d", event.at, *value, event.seq, event.delay))
	}
	return strings.Join(parts, ";")
}

func newRuntimeTimerReceipt(t *testing.T, c runtimeTimerFixture) (result string) {
	synctest.Test(t, func(t *testing.T) {
		events := make(chan runtimeTimerEvent, 8)
		base := time.Now()
		timer := time.GoLeanRuntimeTimerNew(time.Duration(c.First), time.Duration(c.Period),
			runtimeTimerCallback(base, events), &c.Argument)
		if timer == nil || timer.C != nil {
			t.Fatal("callback timer lacks its initialized channel-free shape")
		}
		result = observeRuntimeTimer(t, events, &c.Argument, c.First, c.Period)
		time.GoLeanRuntimeTimerStop(timer)
	})
	return result
}

func prepareRuntimeTimer(t *testing.T, c *runtimeTimerFixture) (*time.Timer, chan runtimeTimerEvent) {
	t.Helper()
	events := make(chan runtimeTimerEvent, 8)
	timer := time.GoLeanRuntimeTimerNew(time.Duration(c.First), 0, runtimeTimerCallback(time.Now(), events), &c.Argument)
	if c.Phase == 1 {
		event := <-events
		if event.at != time.Duration(c.First) {
			t.Fatalf("initial callback at %v, want %d ns", event.at, c.First)
		}
	} else if c.Phase == 2 {
		if !time.GoLeanRuntimeTimerStop(timer) {
			t.Fatal("initial active timer did not stop")
		}
	}
	return timer, events
}

func stopRuntimeTimerReceipt(t *testing.T, c runtimeTimerFixture) (result string) {
	synctest.Test(t, func(t *testing.T) {
		timer, events := prepareRuntimeTimer(t, &c)
		wasActive := time.GoLeanRuntimeTimerStop(timer)
		again := time.GoLeanRuntimeTimerStop(timer)
		time.Sleep(time.Duration(c.First + 1))
		synctest.Wait()
		if len(events) != 0 {
			t.Fatal("stopped timer delivered a callback")
		}
		result = fmt.Sprintf("%t:%t", wasActive, again)
	})
	return result
}

func resetRuntimeTimerReceipt(t *testing.T, c runtimeTimerFixture) (result string) {
	synctest.Test(t, func(t *testing.T) {
		timer, events := prepareRuntimeTimer(t, &c)
		wasActive := time.GoLeanRuntimeTimerReset(timer, time.Duration(c.Replacement), time.Duration(c.Period))
		result = fmt.Sprintf("%t:%s", wasActive, observeRuntimeTimer(t, events, &c.Argument, c.Replacement, c.Period))
		time.GoLeanRuntimeTimerStop(timer)
	})
	return result
}
