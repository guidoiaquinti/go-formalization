package adler32

import (
	"fmt"
	"math/rand/v2"
	"os"
	"strings"
	"testing"
)

func TestGoLeanAdler32State(t *testing.T) {
	var rows strings.Builder
	var absent *digest
	for _, read := range []func(){func() { absent.Sum32() }, absent.Reset} {
		func() {
			defer func() {
				if recover() == nil {
					t.Error("operation on nil digest did not panic")
				}
			}()
			read()
		}()
	}
	if absent.Size() != 4 || absent.BlockSize() != 4 {
		t.Fatal("size methods must return four with a nil receiver")
	}
	fmt.Fprintln(&rows, "0 0|panic panic 4 4")

	add := func(word uint32) {
		state := digest(word)
		if got := state.Sum32(); got != word || uint32(state) != word {
			t.Fatalf("Sum32 from %#08x returned %#08x or changed the state", word, got)
		}
		if state.Size() != 4 || state.BlockSize() != 4 || uint32(state) != word {
			t.Fatalf("size methods modified digest %#08x or returned a non-four value", word)
		}
		state.Reset()
		if uint32(state) != 1 {
			t.Fatalf("Reset from %#08x produced %#08x", word, uint32(state))
		}
		fmt.Fprintf(&rows, "1 %d|%d 1 4 4\n", word, word)
	}
	for word := range 256 {
		add(uint32(word))
	}
	for _, word := range []uint32{0x0000ffff, 0x00010000, 0x7fffffff, 0x80000000, 0xffff0000, 0xfffffffe, 0xffffffff} {
		add(word)
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 17_000 {
			add(random.Uint32())
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_ADLER32_STATE_ROWS"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
