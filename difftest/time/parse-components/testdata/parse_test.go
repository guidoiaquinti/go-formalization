package time_test

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"
)

func parserWire(s string) string {
	parts := make([]string, len(s))
	for i := range len(s) {
		parts[i] = strconv.Itoa(int(s[i]))
	}
	return strings.Join(parts, ",")
}

func TestGoLeanParseComponents(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_TIME_PARSE_COMPONENTS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	d := json.NewDecoder(f)
	for i := 0; ; i++ {
		var row struct {
			Input     []byte
			Index     int
			Separator byte
			Fixed     bool
			Want      string
		}
		if err := d.Decode(&row); err != nil {
			if err == io.EOF && i > 0 {
				t.Logf("%d pinned rows per declaration", i)
				return
			}
			t.Fatal(err)
		}
		s := string(row.Input)
		ds, panicked, digitEqual := time.GoLeanTimeDigit(s, row.Index)
		if !digitEqual {
			t.Fatalf("row %d: digit instantiations disagree", i)
		}
		digit := strconv.FormatBool(ds)
		if panicked {
			digit = "panic"
		}
		comma, trimmed, numbers, tails, faults, sentinels := time.GoLeanTimeParseFields(s, row.Fixed, row.Separator)
		if !sentinels {
			t.Fatalf("row %d: fixed-width parser returned an unexpected sentinel", i)
		}
		x, rest, leadFault, n, intFault, genericEqual := time.GoLeanTimeParseGeneric(s)
		if !genericEqual {
			t.Fatalf("row %d: generic instantiations or exact sentinels disagree", i)
		}
		take := func(number uint64, rest string, bad bool) string {
			if bad {
				return "bad:" + parserWire(rest)
			}
			return fmt.Sprintf("%d:%s", number, parserWire(rest))
		}
		integer := strconv.Itoa(n)
		if intFault {
			integer = "bad"
		}
		got := fmt.Sprintf("%s|%t|%s|%s|%s|%s|%s", digit, comma, parserWire(trimmed),
			take(uint64(numbers[0]), tails[0], faults[0]), take(uint64(numbers[1]), tails[1], faults[1]),
			take(x, rest, leadFault), integer)
		if got != row.Want {
			t.Fatalf("row %d %+v: Go %q, Lean %q", i, row, got, row.Want)
		}
	}
}
