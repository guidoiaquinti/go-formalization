package main

import (
	"bufio"
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"maps"
	"math"
	"math/bits"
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
	Query            int32
	Upper, Inclusive bool
	Entries          []entry
	Want             string
}

func oracle(c fixture) string {
	es := c.Entries
	missing := entry{Key: math.MinInt32}
	wire := func(e entry) string { return fmt.Sprintf("%d:%d", e.Key, e.Data) }
	head := func(es []entry) entry {
		if len(es) == 0 {
			return missing
		}
		return es[0]
	}
	last := func(es []entry) entry {
		if len(es) == 0 {
			return missing
		}
		return es[len(es)-1]
	}
	pivot := func(es []entry) int {
		i := (len(es) - 1) / 2
		if c.Upper {
			i = len(es) / 2
		}
		return i
	}
	root := missing
	summary, leaf := "-", "-"
	h := bits.Len(uint(len(es)))
	if len(es) > 0 {
		i := pivot(es)
		root = es[i]
		l, r := missing, missing
		if i > 0 {
			l = es[pivot(es[:i])]
		}
		if i+1 < len(es) {
			r = es[i+1+pivot(es[i+1:])]
		}
		summary = fmt.Sprintf("%s:%d:%s:%s", wire(root), h, wire(l), wire(r))
		leaf = fmt.Sprint(len(es) == 1)
	}
	exact, lower, upper := missing, missing, missing
	visit := make([]string, len(es))
	for i, e := range es {
		visit[i] = wire(e)
		if e.Key == c.Query {
			exact = e
		}
		if e.Key < c.Query || c.Inclusive && e.Key == c.Query {
			lower = e
		}
		if upper == missing && (e.Key > c.Query || c.Inclusive && e.Key == c.Query) {
			upper = e
		}
	}
	fresh := fmt.Sprintf("%d:0:1:%s:%s", max(c.Query, math.MinInt32+1), wire(missing), wire(missing))
	return fmt.Sprintf("%s|%d|%s|%d|%s|%s|%s|%s|%s|%s|%s|%s", fresh, root.Data, wire(root), h, leaf,
		strings.Join(visit, ","), wire(exact), wire(head(es)), wire(last(es)), wire(lower), wire(upper), summary)
}

func main() {
	f, err := os.CreateTemp("", "compiler-avl-node-meta-*")
	must(err)
	defer os.Remove(f.Name())
	defer f.Close()
	writer := bufio.NewWriter(f)
	enc := gob.NewEncoder(writer)
	compare := func(label string, rows []fixture) {
		var input bytes.Buffer
		for i := range rows {
			c := &rows[i]
			c.Want = oracle(*c)
			u, eq := 0, 0
			if c.Upper {
				u = 1
			}
			if c.Inclusive {
				eq = 1
			}
			fmt.Fprint(&input, c.Query, " ", u, " ", eq)
			for _, e := range c.Entries {
				fmt.Fprint(&input, " ", e.Key, " ", e.Data)
			}
			fmt.Fprintln(&input)
		}
		for i, got := range check.LeanRows("godiff-compiler-abt-node-meta", len(rows), &input) {
			if got != rows[i].Want {
				log.Fatalf("%s row %+v: Lean %q oracle %q", label, rows[i], got, rows[i].Want)
			}
			must(enc.Encode(rows[i]))
		}
		fmt.Printf("%s: %d Lean rows matched ordered-entry oracle\n", label, len(rows))
	}
	keys := []int32{math.MinInt32 + 1, -2, 0, 2, math.MaxInt32}
	var fixed []fixture
	for mask := range 1 << len(keys) {
		var entries []entry
		for i, k := range keys {
			if mask>>i&1 != 0 {
				entries = append(entries, entry{k, uint8(i)})
			}
		}
		for _, q := range []int32{math.MinInt32, math.MinInt32 + 1, -3, -2, 0, 2, 3, math.MaxInt32} {
			for _, upper := range []bool{true, false} {
				for _, incl := range []bool{true, false} {
					fixed = append(fixed, fixture{q, upper, incl, entries, ""})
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
				set := make(map[int32]uint8)
				for range rng.Intn(18) {
					k := int32(rng.Uint32())
					if i%2 == 0 {
						k = int32(rng.Intn(31) - 15)
					}
					if k == math.MinInt32 {
						k++
					}
					set[k] = uint8(rng.Intn(6))
				}
				order := slices.Sorted(maps.Keys(set))
				entries := make([]entry, len(order))
				for j, k := range order {
					entries[j] = entry{k, set[k]}
				}
				query := int32(rng.Uint32())
				if len(order) > 0 && i%2 == 0 {
					query = order[rng.Intn(len(order))]
				}
				rows[i] = fixture{query, rng.Intn(2) == 1, rng.Intn(2) == 1, entries, ""}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(writer.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_COMPILER_ABT_NODE_META", f.Name()))
	must(check.TestInPackage("cmd/compile/internal/abt", "TestGoLeanABTNodeMeta", "difftest/cmd/compile/internal/abt/node-meta/testdata/meta_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
