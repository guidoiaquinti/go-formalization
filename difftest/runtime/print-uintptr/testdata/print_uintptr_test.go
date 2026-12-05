package runtime_test

import (
	"encoding/json"
	"io"
	"os"
	"runtime"
	"testing"
)

func TestGoLeanPrintUintptr(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_RUNTIME_PRINT_UINTPTR"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	decode := json.NewDecoder(f)
	for {
		var fixture struct {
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
		if got := runtime.CaptureGoLeanPrintUintptr(fixture.MinDigits, uintptr(fixture.Value)); got != fixture.Want {
			t.Fatalf("width %d value %d: Go = %q, want %q", fixture.MinDigits, fixture.Value, got, fixture.Want)
		}
	}
}
