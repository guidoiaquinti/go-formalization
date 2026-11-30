package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Wall, Ext            uint64
	Mode, Offset         int
	Prefix, Name, Layout []byte
	Want                 string
}

func main() {
	rows := []fixture{
		row(1970, 1, 0, 0, 0, 0, "", "!", "", ""),
		row(1970, 1, 0, 0, 0, 0, "", "\x00\xff", "raw\x00\xff", "raw\x00\xff"),
		row(-1, 2, 12, 0, 0, 0, "", "!", "_2006|06|_2|__2|002|03|PM", "_-0001|01| 2|  2|002|12|PM"),
		row(1970, 1, 0, 120000000, 0, 0, "", "!", time.RFC3339, "1970-01-01T00:00:00Z"),
		row(1970, 1, 0, 120000000, 0, 0, "", "!", time.RFC3339Nano, "1970-01-01T00:00:00.12Z"),
		row(1970, 1, 0, 120000000, 0, 0, "", "!", time.RFC3339Nano+"x", "1970-01-01T00:00:00.12Zx"),
		row(1970, 1, 0, 0, 1, -59, "", "!", "-07:00:00|Z07:00:00|MST", "+00:00:-59|+00:00:-59|+0000"),
		row(1970, 1, 0, 0, 1, -86401, "x\xff", "!", "-07:00:00|Z07:00:00|MST", "-24:00:01|-24:00:01|x\xff"),
		row(1970, 1, 0, 0, 1, 86401, "", "!", "Z070000|MST", "+240001|+2400"),
		row(1970, 1, 0, 120000000, 0, 0, "", "!", "."+strings.Repeat("9", 4097), ".1"),
	}
	f, err := os.CreateTemp("", "golean-time-layout-review-")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input bytes.Buffer
	for _, c := range rows {
		must(enc.Encode(c))
		fmt.Fprint(&input, strconv.IntSize, " ", c.Wall, " ", c.Ext, " ", c.Mode, " ", c.Offset, " ", len(c.Prefix), " ", len(c.Name))
		for _, raw := range [][]byte{c.Prefix, c.Name, c.Layout} {
			for _, b := range raw {
				fmt.Fprint(&input, " ", b)
			}
		}
		fmt.Fprintln(&input)
	}
	must(f.Close())
	got := check.LeanRows("godiff-time-layout-render", len(rows), &input)
	for i, actual := range got {
		if actual != rows[i].Want {
			log.Fatalf("row %d got %q expected %q", i, actual, rows[i].Want)
		}
	}
	mutants := []struct {
		row, field int
		wrong      string
	}{
		{2, 2, "!-0001|01| 2|  2|002|12|PM"}, // consume the sentinel underscore
		{3, 1, "!1970-01-01T00:00:00.12Z"},   // enable nanos in plain RFC3339
		{4, 1, "!1970-01-01T00:00:00Z"},      // skip nanoseconds in RFC3339Nano
		{5, 0, "1970-01-01T00:00:00.12Z"},    // overlook the trailing layout literal
		{6, 2, "!-00:00:59|-00:00:59|-0000"}, // take sign before truncating the offset
		{9, 0, ".12"},                        // fail to mask the precision to twelve bits
	}
	for i, m := range mutants {
		if strings.Split(got[m.row], "|")[m.field] == wire(m.wrong) {
			log.Fatalf("accepted mutant %d", i)
		}
	}
	must(os.Setenv("GOLEAN_TIME_LAYOUT_RENDER", f.Name()))
	must(check.TestInPackage("time", "TestGoLeanLayoutRender", "difftest/time/layout-render/testdata/export_test.go", "difftest/time/layout-render/testdata/layout_test.go"))
	fmt.Printf("time layout review: %d pinned Go/Lean cases and %d mutants rejected\n", len(rows), len(mutants))
}

func row(year, day, hour, nanos, mode, offset int, name, prefix, layout, output string) fixture {
	seconds := time.Date(year, 1, day, hour, 0, 0, 0, time.FixedZone("fixed", offset)).Unix()
	return fixture{uint64(nanos), uint64(seconds) + 62135596800, mode, offset, []byte(prefix), []byte(name), []byte(layout),
		wire(output) + "|" + wire(prefix+output) + "|" + wire(prefix+output)}
}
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
