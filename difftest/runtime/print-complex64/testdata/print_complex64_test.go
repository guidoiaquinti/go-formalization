package runtime_test

import (
	"encoding/json"
	"io"
	"math"
	"os"
	"runtime"
	"testing"
)

func TestGoLeanPrintComplex64(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_RUNTIME_PRINT_COMPLEX64"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	decode := json.NewDecoder(f)
	for {
		var fixture struct {
			Real uint32
			Imag uint32
			Want string
		}
		err := decode.Decode(&fixture)
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		if got := runtime.CaptureGoLeanPrintComplex64(complex(math.Float32frombits(fixture.Real), math.Float32frombits(fixture.Imag))); got != fixture.Want {
			t.Fatalf("real %08x imaginary %08x: Go = %q, want %q", fixture.Real, fixture.Imag, got, fixture.Want)
		}
	}
}
