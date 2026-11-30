package runtime_test

import (
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"runtime"
	"testing"
)

func TestGoLeanSpanGeometryIndependent(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_RUNTIME_SPAN_REVIEW"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(f)
	for i := range 6 {
		var r struct {
			Input [6]uint64
			Want  string
		}
		if err := dec.Decode(&r); err != nil {
			t.Fatalf("row %d: %v", i, err)
		}
		x := r.Input
		a, noScan := runtime.GoLeanSpanGeometry(x[0], x[1], x[2], x[3], x[4], x[5])
		if got := fmt.Sprintf("%d %d %d %d %d %d %t", a[0], a[1], a[2], a[3], a[4], a[5], noScan); got != r.Want {
			t.Fatalf("row %d: got %q, want %q", i, got, r.Want)
		}
	}
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		t.Fatalf("expected end of rows: %v", err)
	}
}
