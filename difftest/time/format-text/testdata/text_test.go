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

func textWire(raw string) string {
	parts := make([]string, len(raw))
	for i := range len(raw) {
		parts[i] = strconv.Itoa(int(raw[i]))
	}
	return strings.Join(parts, ",")
}

func TestGoLeanFormatText(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_TIME_FORMAT_TEXT"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	d := json.NewDecoder(f)
	for i := 0; ; i++ {
		var row struct {
			N, Count       int
			A, B, C, Value []byte
			Want           string
		}
		if err := d.Decode(&row); err != nil {
			if err == io.EOF && i > 0 {
				t.Logf("%d pinned rows per declaration", i)
				return
			}
			t.Fatal(err)
		}
		a, value := string(row.A), string(row.Value)
		matched, panicFlag := time.GoLeanTimeTextMatch(value, a)
		matchText := strconv.FormatBool(matched)
		if panicFlag {
			matchText = "panic"
		}
		lower, index, suffix, rest, skipOK, sentinels :=
			time.GoLeanTimeFormatText([]string{a, string(row.B), string(row.C)}[:row.Count], value, a)
		if !sentinels {
			t.Fatalf("row %d: unexpected error identity", i)
		}
		got := fmt.Sprintf("%t|%s|%d:%s|%t:%s|%s|%s", lower, matchText, index, textWire(suffix),
			skipOK, textWire(rest), time.Month(row.N).String(), time.Weekday(row.N).String())
		if got != row.Want {
			t.Fatalf("row %d %+v: Go %q, Lean %q", i, row, got, row.Want)
		}
	}
}
