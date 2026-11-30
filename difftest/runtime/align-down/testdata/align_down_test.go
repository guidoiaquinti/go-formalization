package runtime_test

import (
	"encoding/json"
	"errors"
	"io"
	"os"
	"runtime"
	"testing"
)

func TestGoLeanAlignDown(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_RUNTIME_ALIGN_DOWN"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	decoder := json.NewDecoder(file)
	for count := 0; ; count++ {
		var c struct{ N, A, Want uintptr }
		if err := decoder.Decode(&c); errors.Is(err, io.EOF) {
			if count == 0 {
				t.Fatal("no alignDown cases")
			}
			t.Logf("%d pinned runtime alignDown results match", count)
			return
		} else if err != nil {
			t.Fatal(err)
		}
		if got := runtime.GoLeanAlignDown(c.N, c.A); got != c.Want {
			t.Fatalf("alignDown(%#x, %#x) = %#x, want %#x", c.N, c.A, got, c.Want)
		}
	}
}
