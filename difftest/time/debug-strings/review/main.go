package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Wall, Ext    uint64
	Mode, Offset int
	Name         []byte
	Want         string
}

func main() {
	const epoch = 62135596800
	packed := uint64(1)<<63 | uint64(-time.Date(1885, 1, 1, 0, 0, 0, 0, time.UTC).Unix())<<30 | 1
	negative := int64(math.MinInt64)
	name := []byte{'a', 255, 0, '"', '\\', 0xc3, 0xa9}
	slash := string(byte(92))
	quoted := "\"a" + slash + "xff" + slash + "x00" + slash + "\"" + slash + slash + slash + "xc3" + slash + "xa9\""
	rows := []fixture{
		{0, epoch, 0, 0, nil, observe("1970-01-01 00:00:00 +0000 UTC", "time.Date(1970, time.January, 1, 0, 0, 0, 0, time.UTC)")},
		{120000000, epoch, 1, 3600, nil, observe("1970-01-01 00:00:00.12 +0000 UTC", "time.Date(1970, time.January, 1, 0, 0, 0, 120000000, time.UTC)")},
		{packed, uint64(negative), 0, 0, nil, observe("1970-01-01 00:00:00.000000001 +0000 UTC m=-9223372036.854775808", "time.Date(1970, time.January, 1, 0, 0, 0, 1, time.UTC)")},
		{packed, 1000000000, 0, 0, nil, observe("1970-01-01 00:00:00.000000001 +0000 UTC m=+1.000000000", "time.Date(1970, time.January, 1, 0, 0, 0, 1, time.UTC)")},
		{0, epoch, 2, 3600, []byte("L"), observe("1970-01-01 01:00:00 +0100 L", "time.Date(1970, time.January, 1, 1, 0, 0, 0, time.Local)")},
		{0, epoch, 3, -59, nil, observe("1969-12-31 23:59:01 +0000 +0000", "time.Date(1969, time.December, 31, 23, 59, 1, 0, time.Location(\"\"))")},
		{0, epoch, 3, 0, name, observe("1970-01-01 00:00:00 +0000 "+string(name), "time.Date(1970, time.January, 1, 0, 0, 0, 0, time.Location("+quoted+"))")},
	}
	f, err := os.CreateTemp("", "golean-time-debug-review-")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input bytes.Buffer
	for _, c := range rows {
		must(enc.Encode(c))
		fmt.Fprint(&input, strconv.IntSize, " ", c.Wall, " ", c.Ext, " ", c.Mode, " ", c.Offset)
		for _, b := range c.Name {
			fmt.Fprint(&input, " ", b)
		}
		fmt.Fprintln(&input)
	}
	must(f.Close())
	got := check.LeanRows("godiff-time-debug-strings", len(rows), &input)
	for i, actual := range got {
		if actual != rows[i].Want {
			log.Fatalf("row %d got %q expected %q", i, actual, rows[i].Want)
		}
	}
	mutants := []struct {
		row, field int
		wrong      string
	}{
		{1, 0, "1970-01-01 00:00:00.120000000 +0000 UTC"},
		{2, 0, "1970-01-01 00:00:00.000000001 +0000 UTC m=+9223372036.854775808"},
		{5, 0, "1969-12-31 23:59:01 -0000 -0000"},
		{4, 1, "time.Date(1970, time.January, 1, 1, 0, 0, 0, time.UTC)"},
		{6, 1, "time.Date(1970, time.January, 1, 0, 0, 0, 0, time.Location(" + strconv.Quote(string(name)) + "))"},
	}
	for i, m := range mutants {
		if strings.Split(got[m.row], "|")[m.field] == wire(m.wrong) {
			log.Fatalf("accepted mutant %d", i)
		}
	}
	must(os.Setenv("GOLEAN_TIME_DEBUG_STRINGS", f.Name()))
	must(check.TestInPackage("time", "TestGoLeanDebugStrings", "difftest/time/debug-strings/testdata/export_test.go", "difftest/time/debug-strings/testdata/debug_test.go"))
	fmt.Printf("time debug format review: %d pinned Go/Lean cases and %d mutants rejected\n", len(rows), len(mutants))
}

func observe(s, goString string) string { return wire(s) + "|" + wire(goString) }
func wire(s string) string {
	out := make([]string, len(s))
	for i := range len(s) {
		out[i] = strconv.Itoa(int(s[i]))
	}
	return strings.Join(out, ",")
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
