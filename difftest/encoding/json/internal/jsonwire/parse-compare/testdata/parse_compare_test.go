package jsonwire

import (
	"bufio"
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanJSONWireParseCompare(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_JSONWIRE_PARSE_COMPARE"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	dec := gob.NewDecoder(bufio.NewReader(file))
	for row := 0; ; row++ {
		var c struct {
			A, B              string
			Rune, Size, Limit int
			Want              string
		}
		if err := dec.Decode(&c); err == io.EOF {
			return
		} else if err != nil {
			t.Fatal(err)
		}
		v, ok := ParseUint([]byte(c.A))
		pointer := TruncatePointer(c.B, c.Limit)
		fields := make([]string, len(pointer))
		for i, b := range []byte(pointer) {
			fields[i] = strconv.Itoa(int(b))
		}
		got := fmt.Sprintf("%d|%d:%t|%s|%t", CompareUTF16([]byte(c.A), []byte(c.B)), v, ok, strings.Join(fields, ","),
			isInvalidUTF8(rune(c.Rune), c.Size))
		if got != c.Want {
			t.Fatalf("row %d on %q vs %q: Go %q, Lean %q", row, c.A, c.B, got, c.Want)
		}
	}
}
