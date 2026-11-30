package main

import (
	"bufio"
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	V    [11]int
	Want string
}

func list(xs []int) string {
	s := make([]string, len(xs))
	for i, v := range xs {
		s[i] = strconv.Itoa(v)
	}
	return strings.Join(s, ",")
}

func oracle(v [11]int) string {
	parent, count, grand, quota, query, idx := v[0], v[1], v[2], v[3], v[4], v[5]
	start, end := 10, 57
	if parent == 1 {
		start, end = 0, 0
	}
	contains := start <= query && query < end
	metadata := []int{parent, 0, start, end}
	var ids []int
	inside := 0
	if contains {
		inside = 2
	}
	for i := range count {
		lo, hi := 11+15*i, 24+15*i
		metadata = append(metadata, 2, i+1, lo, hi)
		ids = append(ids, 3+i)
		if lo <= query && query < hi {
			inside = 3 + i
		}
	}
	if grand == 1 {
		metadata = append(metadata, 3, 1, 14, 17)
		if 14 <= query && query < 17 {
			inside = 6
		}
	}
	child := 0
	if count > 0 {
		child = ids[idx]
	}
	lookup := map[int]int{}
	pool := [4]string{"a", "A", "alpha", "_"}
	var names []string
	var receipts []int
	for i, key := range v[6:9] {
		oldParent := 0
		if i == 1 && v[10] == 1 {
			oldParent = 7
		}
		old, duplicate := lookup[key]
		if !duplicate {
			lookup[key] = i + 1
			names = append(names, pool[key])
			if oldParent == 0 {
				oldParent = 2
			}
		}
		receipts = append(receipts, old, oldParent)
	}
	slices.Sort(names)
	return fmt.Sprintf("%s|%d:%d:%s|%t:%d|%d:%s:%d:%s", list(metadata), count, child, list(ids[:min(quota, count)]),
		contains, inside, len(names), strings.Join(names, ","), lookup[v[9]], list(receipts))
}

func main() {
	f, err := os.CreateTemp("", "golean-scope-meta-*.gob")
	must(err)
	defer os.Remove(f.Name())
	buf := bufio.NewWriter(f)
	enc := gob.NewEncoder(buf)
	compare := func(label string, rows []fixture) {
		var input bytes.Buffer
		for i := range rows {
			c := &rows[i]
			c.Want = oracle(c.V)
			must(enc.Encode(*c))
			for _, x := range c.V {
				fmt.Fprint(&input, x, " ")
			}
			fmt.Fprintln(&input)
		}
		for i, got := range check.LeanRows("godiff-go-types-scope-metadata", len(rows), &input) {
			if got != rows[i].Want {
				log.Fatalf("%s row %+v yielded %q", label, rows[i], got)
			}
		}
		fmt.Printf("%s: %d scope metadata rows\n", label, len(rows))
	}
	var fixed []fixture
	points := []int{0, 9, 10, 11, 14, 16, 17, 23, 24, 25, 26, 38, 39, 41, 53, 54, 56, 57, 58}
	for parent := range 2 {
		for count := range 4 {
			for grand := range 1 + min(count, 1) {
				for _, q := range points {
					for quota := range 5 {
						fixed = append(fixed, fixture{V: [11]int{parent, count, grand, quota, q, 0, q % 4, quota % 4, (q + quota) % 4, (q + 1) % 4, quota % 2}})
					}
				}
			}
		}
	}
	compare("fixed", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		r := rand.New(rand.NewSource(seed))
		for block := range 4 {
			rows := make([]fixture, 5000)
			for i := range rows {
				count := r.Intn(4)
				rows[i].V = [11]int{r.Intn(2), count, r.Intn(1 + min(count, 1)), r.Intn(5), r.Intn(65),
					r.Intn(max(1, count)), r.Intn(4), r.Intn(4), r.Intn(4), r.Intn(4), r.Intn(2)}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(buf.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_SCOPE_METADATA", f.Name()))
	must(check.TestInPackage("go/types", "TestGoLeanScopeMetadata", "difftest/go/types/scope-meta/testdata/scope_test.go"))
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
