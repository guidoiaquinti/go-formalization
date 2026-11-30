package strconv_test

import (
	"encoding/gob"
	inner "internal/strconv"
	"io"
	"os"
	"strconv"
	"strings"
	"testing"
)

type goLeanFloatTextFixture struct {
	Mantissa                                 uint64
	MantBits, Exp, XPrecision, DP, Precision int
	XFormat, Format                          byte
	Negative, Shortest                       bool
	Dst, Digits, Want                        string
}

func TestGoLeanFloatText(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_STRCONV_FLOAT_TEXT"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	decoder := gob.NewDecoder(file)
	wire := func(input []byte) string {
		fields := make([]string, len(input))
		for i, b := range input {
			fields[i] = strconv.Itoa(int(b))
		}
		return strings.Join(fields, ",")
	}
	for i := 0; ; i++ {
		var row goLeanFloatTextFixture
		if err := decoder.Decode(&row); err != nil {
			if err != io.EOF || i == 0 {
				t.Fatalf("row %d: %v", i, err)
			}
			break
		}
		got := strings.Join([]string{
			wire(inner.GoLeanFmtB([]byte(row.Dst), row.Negative, row.Mantissa, row.Exp)),
			wire(inner.GoLeanFmtX([]byte(row.Dst), row.XPrecision, row.XFormat, row.Negative, row.Mantissa, row.Exp, row.MantBits)),
			wire(inner.GoLeanFmtEFG([]byte(row.Dst), row.Negative, []byte(row.Digits), row.DP, len(row.Digits), row.Precision, row.Format, row.Shortest)),
		}, "|")
		if got != row.Want {
			t.Fatalf("row %d %+v: Go %q", i, row, got)
		}
	}
}
