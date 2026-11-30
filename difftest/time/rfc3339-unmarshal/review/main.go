package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Raw, JSON         []byte
	Mode, LocalOffset int
	Want              string
}

func main() {
	const initial = "123456789,62135596800,0,0:"
	const epoch = "0,62135596800,0,0:ok"
	const fractional = "900000000,62135596800,0,0:ok"
	const localZone = "0,62135595000,2,3600:ok"
	const fixedZone = "0,62135595000,3,3600:ok"
	const emptyError = "parsing time \"\" as \"2006-01-02T15:04:05Z07:00\": cannot parse \"\" as \"2006\""
	failure := "0,0,0,0:parse:" + wire(emptyError)
	rows := []fixture{
		{[]byte("1970-01-01T00:00:00Z"), []byte("\"1970-01-01T00:00:00Z\""), 0, 0, triple(epoch, epoch, epoch)},
		{[]byte("1970-01-01T00:00:00.9Z"), []byte("null"), 1, 3600, triple(fractional, fractional, initial+"ok")},
		{[]byte("1970-01-01T00:30:00+01:00"), []byte("\"1970-01-01T00:30:00+01:00\""), 0, 3600, triple(localZone, localZone, localZone)},
		{[]byte("1970-01-01T00:30:00+01:00"), []byte("42"), 2, 0, triple(fixedZone, fixedZone, initial+"json")},
		{nil, []byte("\"\""), 0, 0, triple(failure, failure, failure)},
		{nil, []byte("\""), 3, 0, triple(failure, failure, initial+"json")},
		{nil, nil, 4, 0, triple(failure, failure, initial+"json")},
	}
	f, err := os.CreateTemp("", "golean-rfc3339-unmarshal-review-")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input bytes.Buffer
	for _, c := range rows {
		must(enc.Encode(c))
		fmt.Fprint(&input, strconv.IntSize, " ", c.Mode, " ", c.LocalOffset)
		for _, b := range c.Raw {
			fmt.Fprint(&input, " ", b)
		}
		fmt.Fprintln(&input)
	}
	must(f.Close())
	got := check.LeanRows("godiff-time-rfc3339-unmarshal", len(rows), &input)
	for i, actual := range got {
		if actual != rows[i].Want {
			log.Fatalf("row %d got %q expected %q", i, actual, rows[i].Want)
		}
	}
	mutants := []struct {
		row, field int
		wrong      string
	}{
		{4, 0, "0,0,0,0:ok"},
		{4, 1, initial + "parse:" + wire(emptyError)},
		{1, 2, "0,0,0,0:ok"},
		{3, 2, "0,0,0,0:json"},
		{4, 2, initial + "parse:" + wire(emptyError)},
	}
	for i, m := range mutants {
		if strings.Split(got[m.row], "|")[m.field] == m.wrong {
			log.Fatalf("accepted mutant %d", i)
		}
	}
	must(os.Setenv("GOLEAN_TIME_RFC_UNMARSHAL", f.Name()))
	must(check.TestInPackage("time", "TestGoLeanRFCUnmarshal", "difftest/time/rfc3339-unmarshal/testdata/export_test.go", "difftest/time/rfc3339-unmarshal/testdata/unmarshal_test.go"))
	fmt.Printf("RFC 3339 unmarshal review: %d Go/Lean observations and %d mutants rejected\n", len(rows), len(mutants))
}

func triple(a, b, c string) string { return a + "|" + b + "|" + c }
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
