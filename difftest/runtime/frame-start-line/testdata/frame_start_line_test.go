package runtime_test

import (
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"runtime"
	"strings"
	"testing"
)

//go:noinline
func goLeanFrameStartLineWitness() (int, runtime.Frame) {
	_, _, firstLine, _ := runtime.Caller(0)
	var pcs [1]uintptr
	n := runtime.Callers(1, pcs[:])
	frame, _ := runtime.CallersFrames(pcs[:n]).Next()
	return firstLine - 1, frame
}

func TestGoLeanFrameStartLine(t *testing.T) {
	var rows strings.Builder
	write := func(start, current, got int) {
		t.Helper()
		if got != start {
			t.Fatalf("frame line %d: start line %d, want %d", current, got, start)
		}
		fmt.Fprintf(&rows, "%d %d|%d\n", start, current, got)
	}
	sample := func(start, current int) {
		t.Helper()
		write(start, current, runtime.GoLeanFrameStartLineSynthetic(start, current))
	}
	start, frame := goLeanFrameStartLineWitness()
	if !strings.HasSuffix(frame.Function, ".goLeanFrameStartLineWitness") || frame.Line <= start {
		t.Fatalf("unexpected native frame: %+v", frame)
	}
	write(start, frame.Line, runtime.GoLeanFrameStartLineNative(frame))
	for _, start := range []int{math.MinInt, -1, 0, 1, math.MaxInt} {
		for _, current := range []int{math.MinInt, -1, 0, 1, math.MaxInt} {
			sample(start, current)
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			sample(int(rng.Uint64()), int(rng.Uint64()))
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_RUNTIME_FRAME_START_LINE"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
