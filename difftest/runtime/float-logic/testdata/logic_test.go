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

func TestGoLeanFloatLogic(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_RUNTIME_FLOAT_LOGIC"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	dec := gob.NewDecoder(file)
	for i := 0; ; i++ {
		var row struct {
			Width int
			X, Y  uint64
			Want  string
		}
		if err := dec.Decode(&row); errors.Is(err, io.EOF) {
			if i == 0 {
				t.Fatal("no floating storage fixtures")
			}
			t.Logf("pinned runtime float logic matched %d native rows", i)
			return
		} else if err != nil {
			t.Fatal(err)
		}
		var got string
		switch row.Width {
		case 32:
			x := runtime.GoLeanFloatLogic32(math.Float32frombits(uint32(row.X)))
			y := runtime.GoLeanFloatLogic32(math.Float32frombits(uint32(row.Y)))
			or := math.Float32bits(float32(runtime.GoLeanFloatOr32(x, y)))
			and := math.Float32bits(float32(runtime.GoLeanFloatAnd32(x, y)))
			got = fmt.Sprintf("%d|%d", or, and)
		case 64:
			x := runtime.GoLeanFloatLogic64(math.Float64frombits(row.X))
			y := runtime.GoLeanFloatLogic64(math.Float64frombits(row.Y))
			or := math.Float64bits(float64(runtime.GoLeanFloatOr64(x, y)))
			and := math.Float64bits(float64(runtime.GoLeanFloatAnd64(x, y)))
			got = fmt.Sprintf("%d|%d", or, and)
		default:
			t.Fatalf("unexpected width %d", row.Width)
		}
		if got != row.Want {
			t.Fatalf("row %d width %d (%016x,%016x): Go = %q, want %q", i, row.Width, row.X, row.Y, got, row.Want)
		}
	}
}
