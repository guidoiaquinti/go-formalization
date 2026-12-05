package runtime_test

import (
	"encoding/json"
	"io"
	"os"
	"runtime"
	"testing"
)

func TestGoLeanNamePieces(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_RUNTIME_NAME_PIECES"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	decode := json.NewDecoder(f)
	for {
		var fixture struct {
			Name string
			Want [5]string
		}
		err := decode.Decode(&fixture)
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		a, b, c, d, e := runtime.FuncNamePiecesForPrint(fixture.Name)
		if got := [5]string{a, b, c, d, e}; got != fixture.Want {
			t.Fatalf("%q: Go = %q, want %q", fixture.Name, got, fixture.Want)
		}
	}
}
