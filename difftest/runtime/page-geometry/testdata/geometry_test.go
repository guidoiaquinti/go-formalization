package runtime_test

import (
	"bufio"
	"encoding/gob"
	"io"
	"os"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanPageGeometry(t *testing.T) {
	profile := [8]uint64{0, 8192, 1 << 22, 1 << 26, 13, 13, 0, 48}
	gotProfile := runtime.GoLeanPageGeometryProfile()
	profile[0] = gotProfile[0]
	if got := gotProfile; got != profile || strconv.IntSize != 64 {
		t.Fatalf("page geometry profile %v differs from %v", got, profile)
	}
	f, err := os.Open(os.Getenv("GOLEAN_RUNTIME_PAGE_GEOMETRY"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(bufio.NewReader(f))
	for i := 0; ; i++ {
		var c struct {
			Address, Index, Offset uint64
			Want                   string
		}
		if err := dec.Decode(&c); err == io.EOF && i == 60168 {
			t.Logf("%d direct native page geometry rows", i)
			return
		} else if err != nil {
			t.Fatalf("row %d: %v", i, err)
		}
		if c.Offset != profile[0] {
			t.Fatalf("fixture arena offset %x differs from native %x", c.Offset, profile[0])
		}
		var parts [9]string
		for j, n := range runtime.GoLeanPageGeometry(c.Address, c.Index) {
			parts[j] = strconv.FormatUint(n, 10)
		}
		if got := strings.Join(parts[:], " "); got != c.Want {
			t.Fatalf("row %d: native %q, Lean %q", i, got, c.Want)
		}
	}
}
