package strconv_test

import (
	"encoding/gob"
	"fmt"
	inner "internal/strconv"
	"io"
	"os"
	"testing"
)

type goLeanDecimalFixture struct {
	Start                    inner.GoLeanDecimalState
	Distance, Short          int
	Left, Right, Input, Want string
}

func TestGoLeanDecimalScale(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_STRCONV_DECIMAL_SCALE"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	dec := gob.NewDecoder(file)
	wire := func(d inner.GoLeanDecimalState) string {
		return fmt.Sprintf("%d,%d,%t,%t,%s", len(d.Digits), d.Point, d.Negative, d.Truncated, d.Digits)
	}
	for i := 0; ; i++ {
		var row goLeanDecimalFixture
		if err := dec.Decode(&row); err != nil {
			if err != io.EOF || i == 0 {
				t.Fatalf("row %d: %v", i, err)
			}
			break
		}
		left, right, shifted, set, ok := inner.GoLeanScaleDecimal(row.Start, row.Distance, row.Short, row.Input)
		got := fmt.Sprintf("%t|%s|%s|%s|%t:%s", inner.GoLeanPrefixIsLessThan([]byte(row.Left), row.Right), wire(left), wire(right), wire(shifted), ok, wire(set))
		if got != row.Want {
			t.Fatalf("row %d %+v: Go %q", i, row, got)
		}
	}
}
