package runtime_test

import (
	"encoding/json"
	"io"
	"os"
	"runtime"
	"testing"
)

func TestGoLeanPrintHexOptions(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_RUNTIME_PRINT_HEX_OPTIONS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	decode := json.NewDecoder(f)
	for {
		var fixture struct {
			Include0x bool
			MinDigits int
			Value     uint64
			Want      string
		}
		err := decode.Decode(&fixture)
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		if got := runtime.CaptureGoLeanPrintHexOptions(fixture.Include0x, fixture.MinDigits, fixture.Value); got != fixture.Want {
			t.Fatalf("prefix %t width %d value %d: Go = %q, want %q", fixture.Include0x, fixture.MinDigits, fixture.Value, got, fixture.Want)
		}
	}
}
