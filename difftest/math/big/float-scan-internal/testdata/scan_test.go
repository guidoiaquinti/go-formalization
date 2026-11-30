package big

import (
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"testing"
)

type scannerFixture struct {
	Text, Want            string
	Base, Precision, Mode int
}

func TestGoLeanFloatScanInternal(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_BIG_FLOAT_SCAN_INTERNAL"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	decoder := gob.NewDecoder(file)
	rows := 0
	for {
		var row scannerFixture
		if err := decoder.Decode(&row); err != nil {
			if err == io.EOF {
				break
			}
			t.Fatal(err)
		}
		rows++
		z := new(Float).SetPrec(uint(row.Precision)).SetMode(RoundingMode(row.Mode))
		reader := strings.NewReader(row.Text)
		f, base, err := z.scan(reader, row.Base)
		rest := row.Text[len(row.Text)-reader.Len():]
		suffix := make([]string, len(rest))
		for i := range suffix {
			suffix[i] = strconv.Itoa(int(rest[i]))
		}
		failure, value := "", "-"
		if err != nil {
			failure = err.Error()
		}
		if f != nil {
			if f != z {
				t.Fatal("scan returned a different receiver")
			}
			magnitude := "0"
			if f.IsInf() {
				magnitude = "inf"
			} else if f.Sign() != 0 {
				rat, _ := f.Rat(nil)
				magnitude = rat.Abs(rat).String()
			}
			value = fmt.Sprintf("%s:%t:%d:%d:%d", magnitude, f.Signbit(), f.Prec(), f.Mode(), f.Acc())
		}
		got := fmt.Sprintf("%d|%s|%s|%s", base, failure, strings.Join(suffix, ","), value)
		if got != row.Want {
			t.Fatalf("row %+v: Go %q", row, got)
		}
	}
	if rows == 0 {
		t.Fatal("no Float.scan rows")
	}
	t.Logf("compared %d Float.scan rows", rows)
}
