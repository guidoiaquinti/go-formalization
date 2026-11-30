package runtime_test

import (
	"encoding/json"
	"errors"
	"io"
	"os"
	"runtime"
	"strconv"
	"testing"
)

func observeDivRoundUp(n, a uintptr) (result string) {
	defer func() {
		if failure := recover(); failure != nil {
			if err, ok := failure.(runtime.Error); !ok || err.Error() != "runtime error: integer divide by zero" {
				panic(failure)
			}
			result = "divide-by-zero"
		}
	}()
	return strconv.FormatUint(uint64(runtime.GoLeanDivRoundUp(n, a)), 10)
}

func TestGoLeanDivRoundUp(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_RUNTIME_DIV_ROUND_UP"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	decoder := json.NewDecoder(file)
	for count := 0; ; count++ {
		var c struct {
			N, A uintptr
			Want string
		}
		if err := decoder.Decode(&c); errors.Is(err, io.EOF) {
			if count == 0 {
				t.Fatal("no differential cases")
			}
			t.Logf("%d pinned runtime rounding results match the oracle", count)
			return
		} else if err != nil {
			t.Fatal(err)
		}
		if got := observeDivRoundUp(c.N, c.A); got != c.Want {
			t.Fatalf("divRoundUp(%d, %d) = %q, want %q", c.N, c.A, got, c.Want)
		}
	}
}
