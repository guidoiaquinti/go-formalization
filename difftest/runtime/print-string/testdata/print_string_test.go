package runtime_test

import (
	"encoding/json"
	"io"
	"os"
	"runtime"
	"testing"
)

func TestGoLeanPrintString(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_RUNTIME_PRINT_STRING"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	decode := json.NewDecoder(f)
	for {
		var fixture []byte
		err := decode.Decode(&fixture)
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		if want := string(fixture); runtime.CaptureGoLeanPrintString(want) != want {
			t.Fatalf("printstring failed byte preservation for %x", fixture)
		}
	}
}
