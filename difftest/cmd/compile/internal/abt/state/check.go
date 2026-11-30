package main

import (
	"bufio"
	"bytes"
	"cmp"
	"encoding/gob"
	"fmt"
	"log"
	"maps"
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
	Key      int32
	Data     uint8
	Inserted []entry
	Want     string
}

func oracle(c fixture) ([]int32, map[int32]uint8, string) {
	tree := make(map[int32]uint8)
	for _, e := range c.Inserted {
		tree[e.Key] = e.Data
	}
	state := func(entries map[int32]uint8) string {
		ordered := slices.Sorted(maps.Keys(entries))
		values := make([]string, len(ordered))
		for i, key := range ordered {
			values[i] = fmt.Sprintf("%d:%d", key, entries[key])
		}
		return fmt.Sprintf("%d:%s", len(values), strings.Join(values, ","))
	}
	ordered := slices.SortedFunc(maps.Keys(tree), cmp.Compare[int32])
	const missing = "-2147483648:0"
	extreme := func(keys []int32) string {
		remaining := maps.Clone(tree)
		value := missing
		if len(keys) > 0 {
			k := keys[0]
			value = fmt.Sprintf("%d:%d", k, remaining[k])
			delete(remaining, k)
		}
		return value + "/" + state(remaining)
	}
	minimum := extreme(ordered)
	maximum := minimum
	if len(ordered) > 0 {
		maximum = extreme(ordered[len(ordered)-1:])
	}
	added := maps.Clone(tree)
	added[c.Key] = c.Data
	deleted := maps.Clone(tree)
	delete(deleted, c.Key)
	var trace []string
	for _, k := range ordered {
		trace = append(trace, fmt.Sprintf("false:%d:%d", k, tree[k]))
	}
	trace = append(trace, "true:"+missing, "true:"+missing)
	original, inserted := state(tree), state(added)
	previous := tree[c.Key]
	result := fmt.Sprintf("%d/%s|%s/%s/%s|%d/%s|%s|%s|%s", previous, inserted, original, original, inserted,
		previous, state(deleted), minimum, maximum, strings.Join(trace, ","))
	return ordered, tree, result
}

func main() {
	file, err := os.CreateTemp("", "golean-compiler-abt-state-*")
	must(err)
	defer os.Remove(file.Name())
	defer file.Close()
	writer := bufio.NewWriter(file)
	enc := gob.NewEncoder(writer)
	compare := func(label string, rows []fixture) {
		var input bytes.Buffer
		for i := range rows {
			c := &rows[i]
			keys, values, want := oracle(*c)
			c.Want = want
			fmt.Fprint(&input, c.Key, " ", c.Data)
			for _, k := range keys {
				fmt.Fprint(&input, " ", k, " ", values[k])
			}
			fmt.Fprintln(&input)
		}
		for i, got := range check.LeanRows("godiff-compiler-abt-state", len(rows), &input) {
			if got != rows[i].Want {
				log.Fatalf("%s row %d: Lean %q oracle %q", label, i, got, rows[i].Want)
			}
			must(enc.Encode(rows[i]))
		}
		fmt.Printf("%s: %d Lean state rows matched independent oracle\n", label, len(rows))
	}
	keys := []int32{math.MinInt32 + 1, -2, 0, 2, math.MaxInt32}
	var fixed []fixture
	for mask := range 1 << len(keys) {
		for order := range len(keys) {
			var inserted []entry
			for j := range keys {
				i := (j + order) % len(keys)
				if mask>>i&1 != 0 {
					inserted = append(inserted, entry{keys[i], uint8(i)})
				}
			}
			for _, query := range []int32{math.MinInt32 + 1, -3, -2, -1, 0, 1, 2, 3, math.MaxInt32} {
				for _, value := range []uint8{0, 5} {
					fixed = append(fixed, fixture{query, value, inserted, ""})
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
				T := make([]entry, rng.Intn(16))
				for j := range T {
					k := int32(rng.Uint32())
					if i%2 == 0 {
						k = int32(rng.Intn(17) - 8)
					}
					if k == math.MinInt32 {
						k++
					}
					T[j] = entry{k, uint8(rng.Intn(6))}
				}
				k := int32(rng.Uint32())
				if k == math.MinInt32 {
					k++
				}
				if len(T) > 0 && i%3 != 0 {
					k = T[rng.Intn(len(T))].Key
				}
				rows[i] = fixture{k, uint8(rng.Intn(6)), T, ""}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(writer.Flush())
	must(file.Close())
	must(os.Setenv("GOLEAN_COMPILER_ABT_STATE", file.Name()))
	must(check.TestInPackage("cmd/compile/internal/abt", "TestGoLeanABTState", "difftest/cmd/compile/internal/abt/state/testdata/state_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
