package big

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

func TestGoLeanFloatFmtDecimal(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_FLOAT_FMT_DECIMAL"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	r := gob.NewDecoder(bufio.NewReader(f))
	wire := func(b []byte) string {
		cells := make([]string, len(b))
		for i, c := range b {
			cells[i] = strconv.Itoa(int(c))
		}
		return strings.Join(cells, ",")
	}
	for row := 0; ; row++ {
		var c struct {
			Exponent, Precision, Spare int
			Marker                     byte
			Digits, Prefix, Want       string
		}
		if err := r.Decode(&c); err != nil {
			if err == io.EOF && row > 0 {
				t.Logf("%d pinned decimal formatting rows", row)
				return
			}
			t.Fatal(err)
		}
		prefix := func() []byte {
			b := make([]byte, len(c.Prefix), len(c.Prefix)+c.Spare)
			copy(b, c.Prefix)
			return b
		}
		d := decimal{mant: []byte(c.Digits), exp: c.Exponent}
		e := fmtE(prefix(), c.Marker, c.Precision, d)
		f := fmtF(prefix(), c.Precision, d)
		if string(d.mant) != c.Digits || d.exp != c.Exponent {
			t.Fatal("formatters changed input")
		}
		if got := fmt.Sprintf("%s|%s", wire(e), wire(f)); got != c.Want {
			t.Fatalf("row %d %+v: pinned Go gave %q", row, c, got)
		}
	}
}
