package runtime_test

import (
	"runtime"
	"strconv"
	"strings"
	"testing"
)

//go:noinline
func independentlyLocatedStartLine(second bool) (int, runtime.Frame) {
	_, _, first, ok := runtime.Caller(0)
	if !ok {
		panic("runtime.Caller did not find the witness")
	}
	var pcs [1]uintptr
	var count int
	if second {
		count = runtime.Callers(1, pcs[:])
	} else {
		count = runtime.Callers(1, pcs[:])
	}
	frame, _ := runtime.CallersFrames(pcs[:count]).Next()
	return first - 1, frame
}

func TestGoLeanFrameStartLineControl(t *testing.T) {
	type lineCase struct{ start, current, observed int }
	cases := []lineCase{}
	startA, frameA := independentlyLocatedStartLine(false)
	startB, frameB := independentlyLocatedStartLine(true)
	if startA != startB || frameA.Line == frameB.Line || frameA.Line <= startA || frameB.Line <= startB ||
		!strings.HasSuffix(frameA.Function, ".independentlyLocatedStartLine") || frameA.Function != frameB.Function {
		t.Fatalf("did not capture two distinct current lines of one function: %+v %+v", frameA, frameB)
	}
	cases = append(cases, lineCase{startA, frameA.Line, runtime.GoLeanFrameStartLineNative(frameA)},
		lineCase{startB, frameB.Line, runtime.GoLeanFrameStartLineNative(frameB)})
	synthetic := func(start, current int) {
		cases = append(cases, lineCase{start, current, runtime.GoLeanFrameStartLineSynthetic(start, current)})
	}
	synthetic(-7, 43)
	synthetic(0, 20)
	synthetic(27, 4)
	synthetic(11, 11)
	wide := strconv.IntSize == 64
	if wide {
		var start int64 = 0x100000007
		synthetic(int(start), 1)
	}
	checks := []struct {
		read     func(lineCase) int
		failures int
	}{
		{func(w lineCase) int { return w.observed }, 0},
		{func(w lineCase) int { return w.current }, 5},
		{func(w lineCase) int { return max(0, w.start) }, 1},
		{func(w lineCase) int {
			if w.start == 0 {
				return w.current
			}
			return w.start
		}, 1},
		{func(w lineCase) int { return int(int32(w.start)) }, 0},
	}
	if wide {
		checks[1].failures++
		checks[4].failures++
	}
	for i, check := range checks {
		failures := 0
		for _, w := range cases {
			if got := check.read(w); got != w.start {
				failures++
				if i == 0 {
					t.Logf("current line %d: start %d, want %d", w.current, got, w.start)
				}
			}
		}
		if failures != check.failures {
			t.Errorf("mode %d: %d failures, want %d", i, failures, check.failures)
		}
	}
}
