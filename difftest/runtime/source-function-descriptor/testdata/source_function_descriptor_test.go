package runtime_test

import (
	"fmt"
	"math/rand/v2"
	"os"
	"runtime"
	"strings"
	"testing"
)

func TestGoLeanSourceFunctionDescriptor(t *testing.T) {
	var rows strings.Builder
	add := func(present bool, input, got runtime.GoLeanSourceDescriptorFields) {
		t.Helper()
		flag := 0
		var want runtime.GoLeanSourceDescriptorFields
		if present {
			flag, want = 1, input
		}
		if got != want {
			t.Fatalf("present=%t fields=%+v: got %+v, want %+v", present, input, got, want)
		}
		fmt.Fprintf(&rows, "%d %d %d %d %d|%d %d %d %d\n",
			flag, input.Module, input.Name, input.Line, input.ID, got.Module, got.Name, got.Line, got.ID)
	}
	sample := func(present bool, module, name, line, id int) {
		t.Helper()
		input := runtime.GoLeanSourceDescriptorFields{Module: module, Name: name, Line: line, ID: id}
		add(present, input, runtime.GoLeanSourceDescriptor(present, module, name, line, id))
	}
	for module := range 3 {
		sample(false, module, 11, 29, 1)
		sample(true, module, 0, 0, 0)
		sample(true, module, 1<<31-1, 1<<31-1, 1)
	}
	linked, got := runtime.GoLeanLinkedSourceDescriptor()
	add(true, linked, got)
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			sample(rng.IntN(2) == 1, rng.IntN(3), int(rng.Int32()), int(rng.Int32()), rng.IntN(2))
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_RUNTIME_SOURCE_FUNCTION_DESCRIPTOR"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
