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

func TestGoLeanFloatClasses(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_RUNTIME_FLOAT_CLASSES"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	input := gob.NewDecoder(f)
	for i := 0; ; i++ {
		var row struct {
			Word uint64
			Want string
		}
		if err := input.Decode(&row); errors.Is(err, io.EOF) {
			if i == 0 {
				t.Fatal("no binary64 cases")
			}
			t.Logf("all pinned runtime predicates matched %d binary64 words", i)
			return
		} else if err != nil {
			t.Fatal(err)
		}
		x := math.Float64frombits(row.Word)
		got := fmt.Sprintf("%t|%t|%t", runtime.GoLeanFloatIsNaN(x),
			runtime.GoLeanFloatIsFinite(x), runtime.GoLeanFloatIsInf(x))
		if got != row.Want {
			t.Fatalf("row %d, %016x: Go = %s, want %s", i, row.Word, got, row.Want)
		}
	}
}
