package alias

import (
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"testing"
)

type overlapSpan struct {
	Start, Size int
}

type overlapFixture struct {
	Shared bool
	X, Y   overlapSpan
	Want   string
}

func takeView(storage []byte, span overlapSpan) []byte {
	if span.Start < 0 {
		return nil
	}
	return storage[span.Start : span.Start+span.Size]
}

func TestGoLeanOverlap(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_CRYPTO_SLICE_ALIAS"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	decoder := gob.NewDecoder(file)
	xStorage := make([]byte, 512)
	disjoint := make([]byte, 512)
	for {
		var c overlapFixture
		if err := decoder.Decode(&c); err != nil {
			if err == io.EOF {
				return
			}
			t.Fatal(err)
		}
		yStorage := disjoint
		if c.Shared {
			yStorage = xStorage
		}
		x, y := takeView(xStorage, c.X), takeView(yStorage, c.Y)
		if got := fmt.Sprintf("%t %t", AnyOverlap(x, y), InexactOverlap(x, y)); got != c.Want {
			t.Fatalf("case %+v: Go got %q", c, got)
		}
	}
}
