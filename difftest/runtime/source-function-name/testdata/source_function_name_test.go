package runtime_test

import (
	"bufio"
	"fmt"
	"math/rand/v2"
	"os"
	"runtime"
	"testing"
)

func TestGoLeanSourceFunctionName(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_RUNTIME_SOURCE_FUNCTION_NAME"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := bufio.NewWriter(f)
	add := func(present bool, table string, offset int, want string) {
		t.Helper()
		got := runtime.GoLeanSourceFunctionName(present, []byte(table), int32(offset))
		if got != want {
			t.Fatalf("table %q offset %d: runtime returned %q, want %q", table, offset, got, want)
		}
		flag := 0
		if present {
			flag = 1
		}
		fmt.Fprintf(rows, "%d %d", flag, offset)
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
	add(true, "", 0, "")
	add(true, "ignored\x00name\x00", 0, "")
	add(true, "\x00\x00", 1, "")
	add(true, "\x00runtime.café\x00", 1, "runtime.café")
	add(true, "\x00foo\x00pkg.bar\x00", 5, "pkg.bar")
	add(false, "", 0, "")
	add(false, "\x00pkg.bar\x00", 1, "")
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
			table := prefix + selected + "\x00" + name() + "\x00"
			present := rng.IntN(2) == 1
			want := ""
			if present {
				want = selected
			}
			add(present, table, len(prefix), want)
		}
	}
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
