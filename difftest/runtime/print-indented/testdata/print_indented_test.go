package runtime_test

import (
	"encoding/json"
	"io"
	"os"
	"runtime"
	"testing"
)

func TestGoLeanPrintIndented(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_RUNTIME_PRINT_INDENTED"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	decode := json.NewDecoder(f)
	for {
		var fixture struct{ Value, Want []byte }
		err := decode.Decode(&fixture)
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		if got := runtime.CaptureGoLeanPrintIndented(string(fixture.Value)); got != string(fixture.Want) {
			t.Fatalf("printindented(%x) emitted %x, want %x", fixture.Value, got, fixture.Want)
		}
	}
}
