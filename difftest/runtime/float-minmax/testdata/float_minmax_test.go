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

func TestGoLeanFloatMinMax(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_RUNTIME_FLOAT_MINMAX"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(f)
	for i := 0; ; i++ {
		var row struct {
			Width int
			X, Y  uint64
			Want  string
		}
		if err := dec.Decode(&row); errors.Is(err, io.EOF) {
			if i == 0 {
				t.Fatal("no float min/max cases")
			}
			t.Logf("pinned runtime generic functions and wrappers matched %d binary storage pairs", i)
			return
		} else if err != nil {
			t.Fatal(err)
		}
		var got string
		switch row.Width {
		case 32:
			x, y := math.Float32frombits(uint32(row.X)), math.Float32frombits(uint32(row.Y))
			a, b := runtime.GoLeanMinMaxFloat32(x), runtime.GoLeanMinMaxFloat32(y)
			got = fmt.Sprintf("%d|%d|%d|%d",
				math.Float32bits(float32(runtime.GoLeanGenericMin32(a, b))), math.Float32bits(float32(runtime.GoLeanGenericMax32(a, b))),
				math.Float32bits(runtime.GoLeanMin32(x, y)), math.Float32bits(runtime.GoLeanMax32(x, y)))
		case 64:
			x, y := math.Float64frombits(row.X), math.Float64frombits(row.Y)
			a, b := runtime.GoLeanMinMaxFloat64(x), runtime.GoLeanMinMaxFloat64(y)
			got = fmt.Sprintf("%d|%d|%d|%d",
				math.Float64bits(float64(runtime.GoLeanGenericMin64(a, b))), math.Float64bits(float64(runtime.GoLeanGenericMax64(a, b))),
				math.Float64bits(runtime.GoLeanMin64(x, y)), math.Float64bits(runtime.GoLeanMax64(x, y)))
		default:
			t.Fatalf("invalid fixture width %d", row.Width)
		}
		if got != row.Want {
			t.Fatalf("row %d width %d (%016x, %016x): Go = %q, want %q", i, row.Width, row.X, row.Y, got, row.Want)
		}
	}
}
