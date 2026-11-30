package time_test

import (
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"runtime"
	"testing"
	"testing/synctest"
	"time"
)

type callbackFixture struct {
	Duration int64
	Cancel   bool
	Tag      int
	Seq      uint64
	Delta    int64
	Want     string
}

func TestGoLeanTimerCallbacks(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_TIME_TIMER_CALLBACKS"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	decoder := gob.NewDecoder(file)
	for i := 0; ; i++ {
		var c callbackFixture
		if err := decoder.Decode(&c); err != nil {
			if err == io.EOF && i > 0 {
				t.Logf("%d pinned Go rows covering AfterFunc and goFunc", i)
				return
			}
			t.Fatal(err)
		}
		got := observeAfterFunc(t, c) + "|" + observeGoFunc(t, c)
		if got != c.Want {
			t.Fatalf("row %d %+v: Go %q, oracle %q", i, c, got, c.Want)
		}
	}
}

func observeAfterFunc(t *testing.T, c callbackFixture) (out string) {
	synctest.Test(t, func(t *testing.T) {
		d := time.Duration(c.Duration)
		events := make(chan int64, 2)
		release := make(chan struct{})
		defer close(release)
		timer := time.AfterFunc(d, func() {
			events <- time.Now().UnixNano()
			<-release
		})
		var delivery string
		if c.Cancel && d > 0 {
			if !timer.Stop() {
				t.Fatal("Stop reported a positive callback timer was inactive")
			}
			delivery = "stopped"
		} else {
			delivery = fmt.Sprint(<-events)
		}
		time.Sleep(max(0, d) + 1)
		synctest.Wait()
		later := "idle"
		select {
		case second := <-events:
			later = fmt.Sprint(second)
		default:
		}
		out = fmt.Sprintf("%t,%s,%s", timer.C != nil, delivery, later)
	})
	return out
}

func observeGoFunc(t *testing.T, c callbackFixture) (out string) {
	synctest.Test(t, func(t *testing.T) {
		release := make(chan struct{})
		done := make(chan struct{}, 2)
		f := func() {
			<-release
			done <- struct{}{}
		}
		type named func()
		args := [4]any{f, nil, named(f), func(int) {}}
		defer func() {
			if failure := recover(); failure != nil {
				if _, ok := failure.(*runtime.TypeAssertionError); !ok {
					panic(failure)
				}
				out = "assert"
			}
		}()
		time.GoLeanGoFunc(args[c.Tag], uintptr(c.Seq), c.Delta)
		close(release)
		if c.Tag != 0 {
			out = "accepted"
			return
		}
		<-done
		synctest.Wait()
		if len(done) != 0 {
			t.Fatal("goFunc invoked its callback more than once")
		}
		out = "spawn"
	})
	return out
}
