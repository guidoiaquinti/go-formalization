package main

import (
	"bufio"
	"bytes"
	"cmp"
	"encoding/gob"
	"fmt"
	"log"
	"math"
	"math/rand"
	"os"
	"slices"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type entry struct {
	Key  int32
	Data uint8
}

type fixture struct {
	Query    int32
	Inserted []entry
	Want     string
}

func oracle(inserted []entry, query int32) ([]entry, string) {
	current := make(map[int32]uint8)
	for _, e := range inserted {
		current[e.Key] = e.Data
	}
	entries := make([]entry, 0, len(current))
	const missing = "-2147483648:0"
	minimum, maximum := entry{Key: math.MaxInt32}, entry{Key: math.MinInt32}
	lower, lowerEq := maximum, maximum
	upper, upperEq := minimum, minimum
	hasMin, hasMax, hasUpper, hasUpperEq := false, false, false, false
	for key, data := range current {
		e := entry{key, data}
		entries = append(entries, e)
		if !hasMin || key < minimum.Key {
			minimum = e
			hasMin = true
		}
		if !hasMax || key > maximum.Key {
			maximum = e
			hasMax = true
		}
		if key < query && key > lower.Key {
			lower = e
		}
		if key <= query && key > lowerEq.Key {
			lowerEq = e
		}
		if key > query && (!hasUpper || key < upper.Key) {
			upper = e
			hasUpper = true
		}
		if key >= query && (!hasUpperEq || key < upperEq.Key) {
			upperEq = e
			hasUpperEq = true
		}
	}
	slices.SortFunc(entries, func(a, b entry) int { return cmp.Compare(a.Key, b.Key) })
	wire := func(e entry, present bool) string {
		if !present {
			return missing
		}
		return fmt.Sprintf("%d:%d", e.Key, e.Data)
	}
	visit := make([]string, len(entries))
	for i, e := range entries {
		visit[i] = wire(e, true)
	}
	return entries, fmt.Sprintf("%t|%t|%d|%s|%d|%s|%s|%s|%s|%s|%s", len(current) == 0, len(current) == 1, len(current),
		strings.Join(visit, ","), current[query], wire(minimum, hasMin), wire(maximum, hasMax),
		wire(lower, lower.Key != math.MinInt32), wire(lowerEq, lowerEq.Key != math.MinInt32), wire(upper, hasUpper), wire(upperEq, hasUpperEq))
}

func main() {
	file, err := os.CreateTemp("", "golean-compiler-abt-observations-*")
	must(err)
	defer os.Remove(file.Name())
	defer file.Close()
	writer := bufio.NewWriter(file)
	enc := gob.NewEncoder(writer)
	compare := func(label string, rows []fixture) {
		var input bytes.Buffer
		for i := range rows {
			c := &rows[i]
			entries, want := oracle(c.Inserted, c.Query)
			c.Want = want
			fmt.Fprint(&input, c.Query)
			for _, e := range entries {
				fmt.Fprint(&input, " ", e.Key, " ", e.Data)
			}
			fmt.Fprintln(&input)
		}
		for i, got := range check.LeanRows("godiff-compiler-abt-observations", len(rows), &input) {
			if got != rows[i].Want {
				log.Fatalf("%s row %d: Lean %q independent oracle %q", label, i, got, rows[i].Want)
			}
			must(enc.Encode(rows[i]))
		}
		fmt.Printf("%s: %d Lean rows matched independent oracle\n", label, len(rows))
	}
	keys := []int32{math.MinInt32 + 1, -1, 0, 1, math.MaxInt32}
	var fixed []fixture
	for m := range 1 << len(keys) {
		for order := range len(keys) {
			for variant := range 2 {
				var inserted []entry
				for j := range keys {
					k := (j + order) % len(keys)
					if m>>k&1 == 0 {
						continue
					}
					inserted = append(inserted, entry{keys[k], uint8(j + 1)})
					if variant == 1 {
						inserted = append(inserted, entry{keys[k], 0})
					}
				}
				for _, q := range []int32{math.MinInt32, math.MinInt32 + 1, -2, -1, 0, 1, 2, math.MaxInt32 - 1, math.MaxInt32} {
					fixed = append(fixed, fixture{q, inserted, ""})
				}
			}
		}
	}
	compare("fixed", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for block := range 4 {
			rows := make([]fixture, 5000)
			for i := range rows {
				tx := make([]entry, rng.Intn(16))
				q := int32(rng.Uint32())
				for j := range tx {
					key := int32(rng.Uint32())
					if i%3 == 0 {
						key = int32(rng.Intn(17) - 8)
					}
					if key == math.MinInt32 {
						key++
					}
					tx[j] = entry{key, uint8(rng.Intn(6))}
				}
				if len(tx) > 0 && i%2 == 0 {
					q = tx[rng.Intn(len(tx))].Key
				}
				rows[i] = fixture{q, tx, ""}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(writer.Flush())
	must(file.Close())
	must(os.Setenv("GOLEAN_COMPILER_ABT_OBSERVATIONS", file.Name()))
	must(check.TestInPackage("cmd/compile/internal/abt", "TestGoLeanABTObservations", "difftest/cmd/compile/internal/abt/observations/testdata/observations_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
