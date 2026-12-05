package runtime_test

import (
	"encoding/json"
	"io"
	"os"
	"runtime"
	"testing"
)

func TestGoLeanPrintQuoted(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_RUNTIME_PRINT_QUOTED"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	decode := json.NewDecoder(f)
	for {
		var fixture struct {
			Value []byte
			Want  string
		}
		err := decode.Decode(&fixture)
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		if got := runtime.CaptureGoLeanPrintQuoted(string(fixture.Value)); got != fixture.Want {
			t.Fatalf("printquoted(%x) emitted %q, want %q", fixture.Value, got, fixture.Want)
		}
	}
}
