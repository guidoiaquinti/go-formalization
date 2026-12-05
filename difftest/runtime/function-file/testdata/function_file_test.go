package runtime_test

import (
	"fmt"
	"math/rand/v2"
	"os"
	"runtime"
	"strings"
	"testing"
)

func TestGoLeanFunctionFile(t *testing.T) {
	var rows strings.Builder
	const missing = ^uint32(0)
	write := func(present bool, unit uint32, index int32, offsets []uint32, names, want string) {
		t.Helper()
		got := runtime.GoLeanFunctionFile(present, unit, index, offsets, []byte(names))
		if got != want {
			t.Fatalf("unit %d entry %d: name %q, want %q", unit, index, got, want)
		}
		flag := 0
		if present {
			flag = 1
		}
		fmt.Fprintf(&rows, "%d %d %d %d", flag, unit, index, len(offsets))
		for _, offset := range offsets {
			fmt.Fprintf(&rows, " %d", offset)
		}
		for i := range len(names) {
			fmt.Fprintf(&rows, " %d", names[i])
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
	write(false, 0, 0, nil, "", "?")
	write(true, 0, 0, []uint32{0}, "first.go\x00", "first.go")
	write(true, 1, 0, []uint32{0, missing}, "first.go\x00", "?")
	write(true, 1, 1, []uint32{0, missing, 9}, "first.go\x00pkg/雪.go\x00", "pkg/雪.go")
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		name := func() string {
			data := make([]byte, 1+rng.IntN(24))
			for i := range data {
				data[i] = 'a' + byte(rng.IntN(26))
			}
			return "fixture/" + string(data) + ".go"
		}
		for range 20000 {
			first, second := name(), name()
			names := first + "\x00" + second + "\x00"
			offsets := []uint32{0, missing, uint32(len(first) + 1), 0}
			expected := []string{first, "?", second, first}
			selected := rng.IntN(len(offsets))
			unit := rng.IntN(selected + 1)
			write(true, uint32(unit), int32(selected-unit), offsets, names, expected[selected])
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_RUNTIME_FUNCTION_FILE"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
