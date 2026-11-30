package runtime_test

import (
	"encoding/gob"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"runtime"
	"testing"
)

func TestGoLeanFloatBits(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_RUNTIME_FLOAT_BITS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	input := gob.NewDecoder(f)
	for i := 0; ; i++ {
		var row struct {
			X, Y uint64
			Want string
		}
		if err := input.Decode(&row); errors.Is(err, io.EOF) {
			if i == 0 {
				t.Fatal("no binary64 cases")
			}
			t.Logf("four pinned runtime helpers matched %d binary64 pairs", i)
			return
		} else if err != nil {
			t.Fatal(err)
		}
		x, y := math.Float64frombits(row.X), math.Float64frombits(row.Y)
		got := fmt.Sprintf("%d|%d|%d|%d", runtime.GoLeanFloat64Bits(x),
			math.Float64bits(runtime.GoLeanFloat64FromBits(row.X)), math.Float64bits(runtime.GoLeanFloat64Abs(x)),
			math.Float64bits(runtime.GoLeanFloat64Copysign(x, y)))
		if got != row.Want {
			t.Fatalf("binary64 row %d (%016x, %016x): Go = %s, want %s", i, row.X, row.Y, got, row.Want)
		}
	}
}
