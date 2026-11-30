package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math"
	"math/rand"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Query  [3]int
	Fields [5]int
	Zones  [][3]int
	Want   string
}

func main() {
	f, err := os.CreateTemp("", "golean-zone-utilities-*")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	compare := func(label string, rows []fixture) {
		var input bytes.Buffer
		for _, r := range rows {
			for _, v := range r.Query {
				fmt.Fprintf(&input, "%d ", v)
			}
			for _, v := range r.Fields {
				fmt.Fprintf(&input, "%d ", v)
			}
			for _, z := range r.Zones {
				fmt.Fprint(&input, z[0], " ", z[1], " ", z[2], " ")
			}
			fmt.Fprintln(&input)
		}
		for i, want := range check.LeanRows("godiff-time-zone-utilities", len(rows), &input) {
			r := rows[i]
			r.Want = want
			must(enc.Encode(r))
		}
		fmt.Printf("zone utilities %s: %d rows\n", label, len(rows))
	}
	var fixed []fixture
	for name := range 5 {
		for _, off := range []int{math.MinInt, -1, 0, 1, math.MaxInt} {
			for dst := range 2 {
				q := [3]int{name, off, dst}
				for field := range 5 {
					fields := [5]int{field, (field + 1) % 5, (field + 2) % 5, (field + 3) % 5, (field + 4) % 5}
					fixed = append(fixed,
						fixture{Query: q, Fields: fields},
						fixture{Query: q, Fields: fields, Zones: [][3]int{q, q}},
						fixture{Query: q, Fields: fields, Zones: [][3]int{{name, off, 1 - dst}, {(name + 1) % 5, off, dst}, {name, ^off, dst}, q, q}},
						fixture{Query: q, Fields: fields, Zones: [][3]int{{name, off, 1 - dst}, {(name + 1) % 5, off, dst}, {name, ^off, dst}}},
					)
				}
			}
		}
	}
	compare("fixed", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		rows := make([]fixture, 20000)
		for i := range rows {
			q := [3]int{rng.Intn(5), int(rng.Uint64()), rng.Intn(2)}
			zones := make([][3]int, rng.Intn(12))
			for j := range zones {
				switch rng.Intn(5) {
				case 0:
					zones[j] = q
				case 1:
					zones[j] = [3]int{q[0], q[1], 1 - q[2]}
				case 2:
					zones[j] = [3]int{(q[0] + 1) % 5, q[1], q[2]}
				case 3:
					zones[j] = [3]int{q[0], ^q[1], q[2]}
				case 4:
					zones[j] = [3]int{rng.Intn(5), int(rng.Uint64()), rng.Intn(2)}
				}
			}
			var fields [5]int
			for j := range fields {
				fields[j] = rng.Intn(5)
			}
			rows[i] = fixture{Query: q, Fields: fields, Zones: zones}
		}
		compare(fmt.Sprint(seed), rows)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_TIME_ZONE_UTILITIES", f.Name()))
	must(check.TestInPackage("time", "TestGoLeanZoneUtilities", "difftest/time/zone-utilities/testdata/export_test.go", "difftest/time/zone-utilities/testdata/utilities_test.go"))
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
