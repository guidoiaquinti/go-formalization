package runtime_test

import (
	"encoding/json"
	"io"
	"math"
	"os"
	"runtime"
	"testing"
)

func TestGoLeanPrintComplex128(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_RUNTIME_PRINT_COMPLEX128"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	decode := json.NewDecoder(f)
	for {
		var fixture struct {
			Real uint64
			Imag uint64
			Want string
		}
		err := decode.Decode(&fixture)
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		if got := runtime.CaptureGoLeanPrintComplex128(complex(math.Float64frombits(fixture.Real), math.Float64frombits(fixture.Imag))); got != fixture.Want {
			t.Fatalf("real %016x imaginary %016x: Go = %q, want %q", fixture.Real, fixture.Imag, got, fixture.Want)
		}
	}
}
