package runtime_test

import (
	"fmt"
	"os"
	"runtime"
	"strings"
	"sync"
	"testing"
)

func checkBlockRate(t *testing.T, f *os.File) {
	if runtime.GoLeanBlockRate() != 0 {
		t.Fatal("owned test process started with active block profiling")
	}
	defer runtime.SetBlockProfileRate(0)
	ticks := runtime.GoLeanProfilerTicks()
	if ticks <= 0 || ticks > 10_000_000_000 {
		t.Fatalf("tick frequency outside bounded arithmetic fixture: %d", ticks)
	}
	for _, rate := range []int{0, 1, 2, 7, 1000, 65535, -1, 1, -7, 0} {
		runtime.SetBlockProfileRate(rate)
		var want int64
		switch {
		case rate == 1:
			want = 1
		case rate > 1:
			want = max(1, int64(rate)*ticks/1_000_000_000)
		}
		if n := runtime.GoLeanBlockRate(); n != uint64(want) {
			t.Fatalf("block rate %d at %d ticks/sec: got %d, want %d", rate, ticks, n, want)
		}
		fmt.Fprintf(f, "block %d %d|%d\n", rate, ticks, want)
	}
}

//go:noinline
func mutexWaiter(m *sync.Mutex, ready chan<- struct{}) {
	close(ready)
	m.Lock()
	m.Unlock()
}

//go:noinline
func releaseContendedMutex(m *sync.Mutex) { m.Unlock() }

func recordMutexEvent() bool {
	var m sync.Mutex
	m.Lock()
	ready := make(chan struct{})
	var group sync.WaitGroup
	group.Go(func() { mutexWaiter(&m, ready) })
	defer func() {
		releaseContendedMutex(&m)
		group.Wait()
	}()
	<-ready

	buf := make([]byte, 65536)
	for range 128 {
		n := runtime.Stack(buf, true)
		if n == len(buf) {
			return false
		}
		for _, trace := range strings.Split(string(buf[:n]), "\n\n") {
			header, _, _ := strings.Cut(trace, "\n")
			if strings.Contains(header, "[sync.Mutex.Lock]:") && strings.Contains(trace, "\n") &&
				strings.Contains(trace, ".mutexWaiter(") {
				return true
			}
		}
		runtime.Gosched()
	}
	return false
}

func mutexFrame(record runtime.BlockProfileRecord) bool {
	frames := runtime.CallersFrames(record.Stack())
	for {
		frame, more := frames.Next()
		if frame.Function == "runtime_test.releaseContendedMutex" {
			return true
		}
		if !more {
			return false
		}
	}
}

func checkMutex(t *testing.T, f *os.File) {
	initial := runtime.SetMutexProfileFraction(-1)
	defer runtime.SetMutexProfileFraction(initial)
	runtime.SetMutexProfileFraction(0)
	state := 0
	for _, rate := range []int{-7, 1, -1, 5, 5, -2, 0, -1, 1} {
		old := state
		if rate >= 0 {
			state = rate
		}
		if returned, stored := runtime.SetMutexProfileFraction(rate), runtime.SetMutexProfileFraction(-1); returned != old || stored != state {
			t.Fatalf("fraction %d: previous=%d stored=%d, want %d %d", rate, returned, stored, old, state)
		}
		fmt.Fprintf(f, "fraction %d %d|%d %d\n", old, rate, old, state)
	}
	if !recordMutexEvent() {
		t.Fatal("worker did not reach the contended mutex's waiting state")
	}
	runtime.SetMutexProfileFraction(0)
	count, ok := runtime.MutexProfile(nil)
	if count < 1 || count > 32 || ok {
		t.Fatalf("nil MutexProfile returned n=%d ok=%t", count, ok)
	}
	var sentinel runtime.BlockProfileRecord
	sentinel.Count, sentinel.Cycles = -1, -1
	for i := range sentinel.Stack0 {
		sentinel.Stack0[i] = 1
	}
	for size := 0; size <= count+1; size++ {
		buffer := make([]runtime.BlockProfileRecord, size+2)
		for index := range buffer {
			buffer[index] = sentinel
		}
		n, ok := runtime.MutexProfile(buffer[:size])
		if n != count || ok != (size >= count) {
			t.Fatalf("MutexProfile size %d returned n=%d ok=%t; count was %d", size, n, ok, count)
		}
		written := 0
		if ok {
			written = n
			var sawFixture bool
			for i, record := range buffer[:n] {
				if record == sentinel {
					t.Fatalf("profile left record %d untouched", i)
				}
				if record.Count > 0 && mutexFrame(record) {
					sawFixture = true
				}
			}
			if !sawFixture {
				t.Fatal("profile did not contain positive samples at the fixture mutex release")
			}
		}
		for _, record := range buffer[written:] {
			if record != sentinel {
				t.Fatalf("size %d modified unwritten profile buffer", size)
			}
		}
		fmt.Fprintf(f, "mutex %d %d|%d %t %d\n", count, size, n, ok, written)
	}
}

func callCPUProfile() (panicValue any) {
	defer func() { panicValue = recover() }()
	runtime.CPUProfile()
	return
}

func TestGoLeanProfileRates(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_RUNTIME_PROFILE_RATE_OUTPUT"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	initial := runtime.GOMAXPROCS(1)
	defer runtime.GOMAXPROCS(initial)
	checkBlockRate(t, f)
	checkMutex(t, f)
	const want = "CPUProfile no longer available"
	if got := callCPUProfile(); got != want {
		t.Fatalf("CPUProfile panic=%#v, want %q", got, want)
	}
	fmt.Fprintf(f, "cpu|%s\n", want)
}
