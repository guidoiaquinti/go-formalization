package runtime_test

import (
	"fmt"
	"math/rand/v2"
	"os"
	"runtime"
	"strings"
	"testing"
)

//go:noinline
func goLeanFrameSymbolOrdinary() runtime.Frame {
	var pcs [1]uintptr
	n := runtime.Callers(1, pcs[:])
	frame, _ := runtime.CallersFrames(pcs[:n]).Next()
	return frame
}

//go:noinline
func goLeanFrameSymbolGeneric[T any]() runtime.Frame {
	var pcs [1]uintptr
	n := runtime.Callers(1, pcs[:])
	frame, _ := runtime.CallersFrames(pcs[:n]).Next()
	return frame
}

func TestGoLeanFrameSymbolName(t *testing.T) {
	var rows strings.Builder
	write := func(frame runtime.Frame, present bool, raw, want string) {
		t.Helper()
		got := runtime.GoLeanFrameSymbolName(frame)
		if got != want {
			t.Fatalf("frame name %q: symbol %q, want %q", frame.Function, got, want)
		}
		flag := 0
		if present {
			flag = 1
		}
		fmt.Fprintf(&rows, "%d %d", flag, len(frame.Function))
		for i := range len(frame.Function) {
			fmt.Fprintf(&rows, " %d", frame.Function[i])
		}
		for i := range len(raw) {
			fmt.Fprintf(&rows, " %d", raw[i])
		}
		fmt.Fprint(&rows, "|name:")
		for i := range len(got) {
			if i != 0 {
				fmt.Fprint(&rows, ",")
			}
			fmt.Fprint(&rows, got[i])
		}
		fmt.Fprintln(&rows)
	}
	for _, witness := range []struct {
		frame        runtime.Frame
		display, raw string
	}{
		{goLeanFrameSymbolOrdinary(), "runtime_test.goLeanFrameSymbolOrdinary", "runtime_test.goLeanFrameSymbolOrdinary"},
		{goLeanFrameSymbolGeneric[int](), "runtime_test.goLeanFrameSymbolGeneric[...]", "runtime_test.goLeanFrameSymbolGeneric[go.shape.int]"},
		{goLeanFrameSymbolGeneric[string](), "runtime_test.goLeanFrameSymbolGeneric[...]", "runtime_test.goLeanFrameSymbolGeneric[go.shape.string]"},
	} {
		if witness.frame.Function != witness.display {
			t.Fatalf("frame name %q, want %q", witness.frame.Function, witness.display)
		}
		write(witness.frame, true, witness.raw, witness.raw)
		frame := witness.frame
		frame.Function = "fixture.displayOnly"
		write(frame, true, witness.raw, witness.raw)
	}
	for _, name := range []string{"", "fixture.abc", "fixture.名", "fixture.Generic[...]"} {
		write(runtime.Frame{Function: name}, false, "metadata.unavailable", name)
	}
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			suffix := make([]byte, rng.IntN(32))
			for i := range suffix {
				suffix[i] = 'a' + byte(rng.IntN(26))
			}
			name := "fixture." + string(suffix)
			write(runtime.Frame{Function: name, Line: rng.IntN(4096)}, false, "metadata.unavailable", name)
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_RUNTIME_FRAME_SYMBOL_NAME"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
