package runtime_test

import (
	"encoding/json"
	"io"
	"math"
	"os"
	"runtime"
	"testing"
)

func TestGoLeanPrintFloat32(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_RUNTIME_PRINT_FLOAT32"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	decode := json.NewDecoder(f)
	for {
		var fixture struct {
			Value uint32
			Want  string
		}
		err := decode.Decode(&fixture)
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		if got := runtime.CaptureGoLeanPrintFloat32(math.Float32frombits(fixture.Value)); got != fixture.Want {
			t.Fatalf("%08x: Go = %q, want %q", fixture.Value, got, fixture.Want)
		}
	}
}
