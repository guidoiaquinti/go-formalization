package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strconv"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Raw              []byte
	Mode, West, East int
	Want             string
}

func main() {
	const reject = "false:0,0,0,0"
	rows := []fixture{
		{nil, 2, 3600, 0, reject},
		{[]byte("1970-01-01T00:00:00Z"), 2, 3600, 0, "true:0,62135596800,0,0"},
		{[]byte("1970-01-01T00:00:00+00:00"), 1, 0, 0, "true:0,62135596800,0,0"},
		{[]byte("1970-01-01T00:30:00+01:00"), 2, 3600, 0, "true:0,62135595000,2,3600"},
		{[]byte("1969-12-31T23:30:00-01:00"), 2, 0, -3600, "true:0,62135598600,2,-3600"},
		{[]byte("1970-01-01T00:30:00+01:00"), 2, 0, 3600, "true:0,62135595000,3,3600"},
		{[]byte("1970-01-01T00:00:00.123456789987Z"), 2, 3600, 0, "true:123456789,62135596800,0,0"},
		{[]byte("1970-01-01T00:00:00.4Z"), 2, 3600, 0, "true:400000000,62135596800,0,0"},
		{[]byte("1970-01-01T00:00:00,4Z"), 2, 3600, 0, reject},
		{[]byte("1900-02-29T00:00:00Z"), 2, 3600, 0, reject},
		{[]byte("1970-01-01T00:00:00+24:00"), 2, 3600, 0, reject},
		{[]byte("1970-01-01T00:00:60Z"), 2, 3600, 0, reject},
	}
	f, err := os.CreateTemp("", "golean-rfc3339-decode-review-")
	must(err)
	defer os.Remove(f.Name())
	enc := json.NewEncoder(f)
	var input bytes.Buffer
	for _, c := range rows {
		must(enc.Encode(c))
		fmt.Fprint(&input, strconv.IntSize, " ", c.Mode, " ", c.West, " ", c.East)
		for _, b := range c.Raw {
			fmt.Fprint(&input, " ", b)
		}
		fmt.Fprintln(&input)
	}
	must(f.Close())
	got := check.LeanRows("godiff-time-rfc3339-decode", len(rows), &input)
	for i, actual := range got {
		if actual != rows[i].Want {
			log.Fatalf("row %d: got %q expected %q", i, actual, rows[i].Want)
		}
	}
	mutations := []struct {
		row   int
		wrong string
	}{
		{1, "true:0,62135596800,2,0"},         // consult local location for Z
		{2, "true:0,62135596800,1,0"},         // retain explicit UTC instead of canonical UTC
		{3, "true:0,62135595000,3,3600"},      // look up the unshifted time
		{4, "true:0,62135591400,2,-3600"},     // subtract the unsigned offset
		{5, "true:0,62135595000,2,3600"},      // reuse local zone on a mismatch
		{6, "true:123456790,62135596800,0,0"}, // round excess fractional digits
		{7, "true:4,62135596800,0,0"},         // fail to scale a short fraction
		{8, "true:400000000,62135596800,0,0"}, // accept comma in the fast path
	}
	for i, m := range mutations {
		if got[m.row] == m.wrong {
			log.Fatalf("accepted mutant %d", i)
		}
	}
	must(os.Setenv("GOLEAN_TIME_RFC3339_DECODE", f.Name()))
	must(check.TestInPackage("time", "TestGoLeanRFC3339Decode", "difftest/time/rfc3339-decode/testdata/export_test.go", "difftest/time/rfc3339-decode/testdata/decode_test.go"))
	fmt.Printf("RFC 3339 fast decode review: %d observations per instantiation and %d mutants rejected\n", len(rows), len(mutations))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
