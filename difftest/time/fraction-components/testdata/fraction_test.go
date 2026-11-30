package time_test

import (
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"
)

func fractionWire(raw string) string {
	cells := make([]string, len(raw))
	for i := range len(raw) {
		cells[i] = strconv.Itoa(int(raw[i]))
	}
	return strings.Join(cells, ",")
}

func TestGoLeanFractionComponents(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_TIME_FRACTION_COMPONENTS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := json.NewDecoder(f)
	for i := 0; ; i++ {
		var row struct {
			Input                    []byte
			Code, Digits, Sep, Count int
			Want                     string
		}
		if err := dec.Decode(&row); err != nil {
			if err == io.EOF && i > 0 {
				t.Logf("%d pinned rows per declaration", i)
				return
			}
			t.Fatal(err)
		}
		packed, digits, separator := time.GoLeanFractionFormat(row.Code, row.Digits, row.Sep)
		value, scale, rest := time.GoLeanLeadingFraction(string(row.Input))
		nanos, outcome, matched := time.GoLeanParseNanoseconds(string(row.Input), row.Count)
		if !matched {
			t.Fatalf("row %d: generic parser instantiations disagree", i)
		}
		if outcome == "ok" || outcome == "negative" {
			outcome += ":" + strconv.Itoa(nanos)
		}
		got := fmt.Sprintf("%d|%d|%d|%d:%d:%s|%s", packed, digits, separator,
			value, math.Float64bits(scale), fractionWire(rest), outcome)
		if got != row.Want {
			t.Fatalf("row %d %+v: Go %q, Lean %q", i, row, got, row.Want)
		}
	}
}
