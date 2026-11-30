package runtime_test

import (
	"encoding/gob"
	"io"
	"os"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanPageGeometryReview(t *testing.T) {
	offset := uint64(0)
	count := 6
	if runtime.GOARCH == "amd64" {
		offset = 0xffff800000000000
		count = 5
	}
	if profile := runtime.GoLeanPageGeometryProfile(); profile != ([8]uint64{offset, 8192, 4194304, 67108864, 13, 13, 0, 48}) {
		t.Fatalf("unexpected pinned geometry %v", profile)
	}
	file, err := os.Open(os.Getenv("GOLEAN_PAGE_GEOMETRY_REVIEW"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	dec := gob.NewDecoder(file)
	for i := 0; ; i++ {
		var c struct {
			Address, Index, Offset uint64
			Want                   string
		}
		if err := dec.Decode(&c); err == io.EOF && i == count {
			return
		} else if err != nil {
			t.Fatal(err)
		}
		if c.Offset != offset {
			t.Fatalf("fixture %d has wrong profile", i)
		}
		var fields [9]string
		for j, value := range runtime.GoLeanPageGeometry(c.Address, c.Index) {
			fields[j] = strconv.FormatUint(value, 10)
		}
		if got := strings.Join(fields[:], " "); got != c.Want {
			t.Fatalf("fixture %d: Go %q, want %q", i, got, c.Want)
		}
	}
}
