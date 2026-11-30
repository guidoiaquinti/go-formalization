package subtle

import (
	"encoding/gob"
	"fmt"
	"internal/runtime/sys"
	"io"
	"os"
	"runtime"
	"strings"
	"testing"
)

type ditFixture struct {
	Supported, Start, Depth, Fault, Issue int
	Want                                  string
}

func ditBit(active bool) string {
	if active {
		return "1"
	}
	return "0"
}

func ditControlTrace(t *testing.T, c ditFixture) (out string) {
	t.Helper()
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	supported := c.Supported != 0
	active := func() bool { return supported && sys.DITEnabled() }
	start := c.Start != 0
	previous, done := start, false
	if supported {
		if start {
			setDITEnabled()
		}
		previous = setDITEnabled()
		if !active() || previous != start {
			t.Fatal("setDITEnabled failed to enable DIT or return its previous state")
		}
		setDITDisabled()
		done = active()
		if done {
			t.Fatal("setDITDisabled failed to clear the hardware bit")
		}
		if start {
			setDITEnabled()
		}
		defer setDITDisabled()
	}

	sentinel := new(int)
	var events strings.Builder
	defer func() {
		problem := recover()
		failure := 0
		if problem == sentinel {
			failure = 1
		} else if _, ok := problem.(runtime.Error); ok && c.Issue == 2 {
			failure = 2
		} else if problem != nil {
			panic(problem)
		}
		out = fmt.Sprintf("%s:%d:%s:%s:%s", events.String(), failure, ditBit(active()), ditBit(previous), ditBit(done))
	}()
	var nested func(int)
	nested = func(depth int) {
		if depth > c.Depth {
			return
		}
		if depth == c.Fault && c.Issue == 2 {
			WithDataIndependentTiming(nil)
			return
		}
		WithDataIndependentTiming(func() {
			events.WriteString(ditBit(active()))
			observed := make(chan bool, 1)
			go func() { observed <- active() }()
			events.WriteString(ditBit(<-observed))
			if depth == c.Fault {
				panic(sentinel)
			}
			nested(depth + 1)
			events.WriteString(ditBit(active()))
		})
	}
	nested(1)
	return ""
}

func TestGoLeanDataIndependentTiming(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_CRYPTO_DIT"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	decoder := gob.NewDecoder(file)
	checked, skipped := 0, 0
	for i := 0; ; i++ {
		var c ditFixture
		if err := decoder.Decode(&c); err != nil {
			if err == io.EOF {
				t.Logf("%d native DIT fixtures compared, %d require a different host capability", checked, skipped)
				return
			}
			t.Fatal(err)
		}
		if (c.Supported != 0) != sys.DITSupported {
			skipped++
			continue
		}
		if got := ditControlTrace(t, c); got != c.Want {
			t.Fatalf("case %d %+v: Go got %q, Lean predicted %q", i, c, got, c.Want)
		}
		checked++
	}
}
