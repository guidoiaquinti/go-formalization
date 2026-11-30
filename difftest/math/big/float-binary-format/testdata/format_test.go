package big

import (
	"bufio"
	"bytes"
	"encoding/gob"
	"io"
	"math"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanFloatBinaryFormat(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_FLOAT_BINARY_FORMAT"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(bufio.NewReader(f))
	wire := func(data []byte) string {
		cells := make([]string, len(data))
		for i, b := range data {
			cells[i] = strconv.Itoa(int(b))
		}
		return strings.Join(cells, ",")
	}
	for i := 0; ; i++ {
		var c struct {
			Kind, Sign, Exp, InputPrec, Mode, OutPrec int
			Sig                                       uint64
			Prefix                                    []byte
			Want                                      string
		}
		if err := dec.Decode(&c); err != nil {
			if err == io.EOF && i > 0 {
				t.Logf("%d pinned Float format rows", i)
				return
			}
			t.Fatal(err)
		}
		x := new(Float).SetPrec(uint(c.InputPrec)).SetMode(RoundingMode(c.Mode))
		switch c.Kind {
		case 0:
			if c.Sign != 0 {
				x.SetFloat64(math.Copysign(0, -1))
			}
		case 1:
			x.SetUint64(c.Sig)
			x.SetMantExp(x, c.Exp)
			if c.Sign != 0 {
				x.Neg(x)
			}
		case 2:
			x.SetInf(c.Sign != 0)
		}
		before := new(Float).Copy(x)
		fields := []string{"-", "-", "-"}
		if !x.IsInf() {
			fields = []string{wire(x.fmtB(bytes.Clone(c.Prefix))), wire(x.fmtP(bytes.Clone(c.Prefix))), wire(x.fmtX(bytes.Clone(c.Prefix), c.OutPrec))}
		}
		for _, format := range []byte{'b', 'p', 'x'} {
			fields = append(fields, wire(x.Append(bytes.Clone(c.Prefix), format, c.OutPrec)), wire([]byte(x.Text(format, c.OutPrec))))
		}
		if got := strings.Join(fields, "|"); got != c.Want {
			t.Fatalf("row %d %+v yielded %q", i, c, got)
		}
		if x.Cmp(before) != 0 || x.Signbit() != before.Signbit() || x.Mode() != before.Mode() || x.Prec() != before.Prec() || x.Acc() != before.Acc() {
			t.Fatalf("row %d changed receiver", i)
		}
	}
}
