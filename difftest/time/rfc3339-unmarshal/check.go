package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"
	"strconv"
	"time"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Raw, JSON         []byte
	LocalOffset, Mode int
	Want              string
}

func main() {
	f, err := os.CreateTemp("", "golean-time-rfc-unmarshal-*")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	compare := func(label string, rows []fixture) {
		var input bytes.Buffer
		for i := range rows {
			c := &rows[i]
			switch c.Mode {
			case 0:
				c.JSON = append(append([]byte{'"'}, c.Raw...), '"')
			case 1:
				c.JSON = []byte("null")
			case 2:
				c.JSON = []byte("42")
			case 3:
				c.JSON = []byte{'"'}
			}
			fmt.Fprint(&input, strconv.IntSize, " ", c.Mode, " ", c.LocalOffset)
			for _, b := range c.Raw {
				fmt.Fprint(&input, " ", b)
			}
			fmt.Fprintln(&input)
		}
		for i, want := range check.LeanRows("godiff-time-rfc3339-unmarshal", len(rows), &input) {
			row := rows[i]
			row.Want = want
			must(enc.Encode(row))
		}
		fmt.Printf("RFC unmarshal %s: %d rows\n", label, len(rows))
	}
	var fixed []fixture
	for _, prefix := range []string{"0000-02-29T00:00:00", "1900-02-28T23:59:59", "1970-01-01T00:00:00", "2000-02-29T03:04:05", "9999-12-31T23:59:59"} {
		for _, fraction := range []string{"", ".0", ".1", ".000000001", ".123456789", ".123456789123"} {
			for _, suffix := range []string{"Z", "+00:00", "-00:00", "+05:30", "-05:30", "+23:59", "-23:59"} {
				for _, offset := range []int{0, 19800, -19800} {
					for mode := range 5 {
						fixed = append(fixed, fixture{Raw: []byte(prefix + fraction + suffix), LocalOffset: offset, Mode: mode})
					}
				}
			}
		}
	}
	for mode := range 5 {
		fixed = append(fixed, fixture{Mode: mode})
	}
	compare("fixed", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		rows := make([]fixture, 20000)
		for i := range rows {
			offset := (rng.Intn(2879) - 1439) * 60
			local := offset
			if i%2 == 0 {
				local = (rng.Intn(2879) - 1439) * 60
			}
			stamp := time.Date(rng.Intn(10000), time.Month(rng.Intn(12)+1), rng.Intn(28)+1,
				rng.Intn(24), rng.Intn(60), rng.Intn(60), rng.Intn(1000000000), time.FixedZone("", offset))
			raw := []byte(stamp.Format(time.RFC3339Nano))
			if i%11 == 0 {
				raw = nil
			}
			rows[i] = fixture{Raw: raw, LocalOffset: local, Mode: rng.Intn(5)}
		}
		compare(fmt.Sprint(seed), rows)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_TIME_RFC_UNMARSHAL", f.Name()))
	must(check.TestInPackage("time", "TestGoLeanRFCUnmarshal", "difftest/time/rfc3339-unmarshal/testdata/export_test.go",
		"difftest/time/rfc3339-unmarshal/testdata/unmarshal_test.go"))
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
