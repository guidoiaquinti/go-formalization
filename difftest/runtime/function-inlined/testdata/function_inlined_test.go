package runtime_test

import (
	"fmt"
	"math/rand/v2"
	"os"
	"runtime"
	"strings"
	"testing"
)

func TestGoLeanFunctionInlined(t *testing.T) {
	var rows strings.Builder
	const sentinel = ^uint32(0)
	write := func(offset uint32) {
		fmt.Fprintf(&rows, "%d|%t\n", offset, runtime.GoLeanFunctionInlined(offset))
	}
	for _, offset := range []uint32{0, 1, 1 << 31, sentinel - 1, sentinel} {
		write(offset)
	}
	for bit := range 32 {
		write(1 << bit)
		write(sentinel ^ (1 << bit))
	}
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			write(rng.Uint32())
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_RUNTIME_FUNCTION_INLINED"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
