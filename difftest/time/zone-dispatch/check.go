package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Mode         int
	Source, Name string
	Want         string
}

func octets(s string) string {
	values := make([]string, len(s))
	for i, b := range []byte(s) {
		values[i] = strconv.Itoa(int(b))
	}
	return strings.Join(values, ",")
}

func oracle(c fixture) string {
	if c.Mode == 1 && strings.HasSuffix(c.Source, "tzdata") {
		return "tzdata|" + octets(c.Source) + "|" + octets(c.Name)
	}
	if c.Source != ".zip" && strings.HasSuffix(c.Source, ".zip") {
		return "zip|" + octets(c.Source) + "|" + octets(c.Name)
	}
	path := c.Name
	if c.Source != "" {
		path = c.Source + "/" + c.Name
	}
	return "file|" + octets(path)
}

func main() {
	f, err := os.CreateTemp("", "golean-time-zone-dispatch-*.gob")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	compare := func(label string, rows []fixture) {
		var input bytes.Buffer
		for _, c := range rows {
			fmt.Fprint(&input, c.Mode, " ", len(c.Source))
			for _, b := range []byte(c.Source + c.Name) {
				fmt.Fprint(&input, " ", b)
			}
			fmt.Fprintln(&input)
		}
		for i, got := range check.LeanRows("godiff-time-zone-dispatch", len(rows), &input) {
			want := oracle(rows[i])
			if got != want {
				log.Fatalf("row %+v: Lean %q, oracle %q", rows[i], got, want)
			}
			rows[i].Want = got
			must(enc.Encode(rows[i]))
		}
		fmt.Printf("%s: %d Lean rows\n", label, len(rows))
	}
	sources := []string{"", ".zip", "zones.zip", "./zones.zip", "bad.zip", "missing.zip",
		"upper.ZIP", "zones.zipx", "tzdata", "prefixtzdata", "upperTZDATA", "dir/", "tzdata/",
		"zones.zip/", "zones.zip/tzdata", "tzdata.zip"}
	names := []string{"", "Zone", "Other", "Sub/Zone", "Compressed", "absent", "Zone/../Zone", "./Zone", "\xff"}
	var fixed []fixture
	for mode := range 2 {
		for _, source := range sources {
			for _, name := range names {
				fixed = append(fixed, fixture{Mode: mode, Source: source, Name: name})
			}
		}
	}
	compare("boundaries", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for block := range 4 {
			rows := make([]fixture, 5000)
			for i := range rows {
				c := fixture{Mode: rng.Intn(2), Source: sources[rng.Intn(len(sources))], Name: names[rng.Intn(len(names))]}
				if i%3 == 0 {
					prefix := make([]byte, rng.Intn(20))
					for j := range prefix {
						prefix[j] = byte('a' + rng.Intn(26))
					}
					c.Source = string(prefix) + c.Source
				}
				if i%5 == 0 {
					c.Name += strconv.Itoa(rng.Intn(999))
				}
				rows[i] = c
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_TIME_ZONE_DISPATCH", f.Name()))
	must(check.TestInPackage("time", "TestGoLeanZoneDispatch",
		"difftest/time/zone-dispatch/testdata/export_test.go",
		"difftest/time/zone-dispatch/testdata/dispatch_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
