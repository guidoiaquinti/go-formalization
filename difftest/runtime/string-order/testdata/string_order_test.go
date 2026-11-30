package runtime_test

import (
	"encoding/gob"
	"errors"
	"io"
	"os"
	"runtime"
	"strings"
	"testing"
	"unsafe"
)

func TestGoLeanStringOrder(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_RUNTIME_STRING_ORDER"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	dec := gob.NewDecoder(file)
	for i := 0; ; i++ {
		var row struct{ X, Y, Want string }
		if err := dec.Decode(&row); errors.Is(err, io.EOF) {
			if i == 0 {
				t.Fatal("no string order cases")
			}
			t.Logf("pinned runtime string min/max matched %d rows", i)
			return
		} else if err != nil {
			t.Fatal(err)
		}
		x, y := row.X, strings.Clone(row.Y)
		if x != "" && y != "" && unsafe.StringData(x) == unsafe.StringData(y) {
			t.Fatal("fixture operands have shared storage")
		}
		observe := func(s string) string {
			if s == "" {
				return "empty"
			}
			if s == x && unsafe.StringData(s) == unsafe.StringData(x) {
				return "first"
			}
			if s == y && unsafe.StringData(s) == unsafe.StringData(y) {
				return "second"
			}
			t.Fatalf("row %d: %q is not either stored operand", i, s)
			return ""
		}
		got := observe(runtime.GoLeanStrMin(x, y)) + "|" + observe(runtime.GoLeanStrMax(x, y))
		if got != row.Want {
			t.Fatalf("row %d: min/max of %q and %q = %s, want %s", i, x, y, got, row.Want)
		}
	}
}
