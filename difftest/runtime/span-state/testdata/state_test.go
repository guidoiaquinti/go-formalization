package runtime_test

import (
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"runtime"
	"testing"
)

const nilSpanStatePanic = "runtime error: invalid memory address or nil pointer dereference"

func TestGoLeanSpanState(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_SPAN_STATE_ROWS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	decoder := gob.NewDecoder(f)
	for i := range 256*256 + 1 {
		var row struct {
			Old, Value uint8
			Null       bool
			Want       string
		}
		if err := decoder.Decode(&row); err != nil {
			t.Fatalf("row %d: %v", i, err)
		}
		got := "panic panic"
		if row.Null {
			for _, write := range []bool{false, true} {
				func() {
					defer func() {
						p, ok := recover().(runtime.Error)
						if !ok || p.Error() != nilSpanStatePanic {
							t.Fatalf("nil receiver, write %t: expected nil pointer runtime panic, got %v", write, p)
						}
					}()
					runtime.GoLeanNilSpanState(write)
				}()
			}
		} else {
			first, stored, last := runtime.GoLeanSpanState(row.Old, row.Value)
			got = fmt.Sprintf("%d %d %d", first, stored, last)
		}
		if got != row.Want {
			t.Fatalf("row %d %+v: Go %q, Lean %q", i, row, got, row.Want)
		}
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		t.Fatalf("expected end of rows: %v", err)
	}
}
