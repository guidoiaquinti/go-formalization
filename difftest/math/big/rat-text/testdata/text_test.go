package big_test

import (
	"bufio"
	"encoding/gob"
	"errors"
	"fmt"
	"io"
	"math/big"
	"os"
	"strconv"
	"strings"
	"testing"
)

func ratTextWire(data []byte) string {
	out := make([]string, len(data))
	for i, b := range data {
		out[i] = strconv.Itoa(int(b))
	}
	return strings.Join(out, ",")
}
func TestGoLeanRatText(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_BIG_RAT_TEXT_ROWS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	in := gob.NewDecoder(bufio.NewReader(f))
	for row := 0; ; row++ {
		var c struct {
			N, D              string
			Precision, Length int
			Backing           []byte
			Want              string
		}
		if err := in.Decode(&c); err != nil {
			if errors.Is(err, io.EOF) && row > 0 {
				t.Logf("%d pinned rational text cases", row)
				return
			}
			t.Fatal(err)
		}
		x := new(big.Rat)
		if c.D != "0" {
			if _, ok := x.SetString(c.N + "/" + c.D); !ok {
				t.Fatal("invalid rational fixture")
			}
		}
		num, den := big.GoLeanRatRefs(x)
		reportedNum, reportedDen := x.Num(), x.Denom()
		if c.D == "0" && (reportedDen == x.Denom() || reportedDen == den) {
			t.Fatal("zero Denom reused storage")
		}
		appendResult := func(operation func([]byte) []byte) string {
			backing := make([]byte, len(c.Backing))
			copy(backing, c.Backing)
			out := operation(backing[:c.Length:len(backing)])
			reuse := cap(out) > 0 && len(backing) > 0 && &out[:cap(out)][0] == &backing[0]
			return fmt.Sprintf("%s:%s:%t", ratTextWire(out), ratTextWire(backing), reuse)
		}
		raw := appendResult(func(buf []byte) []byte { return big.GoLeanRatMarshal(x, buf) })
		text := appendResult(func(buf []byte) []byte {
			out, e := x.AppendText(buf)
			if e != nil {
				t.Fatal(e)
			}
			return out
		})
		marshaled, e := x.MarshalText()
		if e != nil {
			t.Fatal(e)
		}
		p, exact := x.FloatPrec()
		got := fmt.Sprintf("%s:%t|%s:%t|%s|%s|%s|%s|%s|%s|%d:%t", reportedNum, reportedNum == num, reportedDen, reportedDen == den,
			raw, x.String(), x.RatString(), text, ratTextWire(marshaled), x.FloatString(c.Precision), p, exact)
		if got != c.Want {
			t.Fatalf("row %d: Go %q want %q", row, got, c.Want)
		}
	}
}
