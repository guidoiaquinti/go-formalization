package runtime_test

import (
	"bufio"
	"fmt"
	"math/rand/v2"
	"os"
	"runtime"
	"testing"
)

func TestGoLeanModuleFunctionName(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_RUNTIME_MODULE_FUNCTION_NAME"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := bufio.NewWriter(f)
	add := func(table string, offset int, want string) {
		t.Helper()
		got := runtime.GoLeanModuleFunctionName([]byte(table), int32(offset))
		if got != want {
			t.Fatalf("table %q offset %d: runtime returned %q, want %q", table, offset, got, want)
		}
		fmt.Fprint(rows, offset)
		for i := range len(table) {
			fmt.Fprintf(rows, " %d", table[i])
		}
		fmt.Fprint(rows, "|name:")
		for i := range len(got) {
			if i != 0 {
				fmt.Fprint(rows, ",")
			}
			fmt.Fprint(rows, got[i])
		}
		fmt.Fprintln(rows)
	}
	add("", 0, "")
	add("ignored\x00name\x00", 0, "")
	add("\x00\x00", 1, "")
	add("\x00runtime.café\x00", 1, "runtime.café")
	add("\x00foo\x00pkg.bar\x00", 5, "pkg.bar")
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		name := func() string {
			data := make([]byte, 1+rng.IntN(24))
			for i := range data {
				data[i] = 'a' + byte(rng.IntN(26))
			}
			return string(data)
		}
		for range 20000 {
			prefix := "\x00" + name() + "\x00"
			selected := name() + "." + name()
			add(prefix+selected+"\x00"+name()+"\x00", len(prefix), selected)
		}
	}
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
