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
	IDs         []byte
	Middle, Old int
	Want        string
}

func oracle(c fixture) string {
	order := make([]int, len(c.IDs))
	for i := range order {
		order[i] = i
	}
	slices.SortFunc(order, func(a, b int) int { return bytes.Compare(c.IDs[a:], c.IDs[b:]) })
	orderWords, ids := make([]string, len(order)), make([]string, len(order))
	for i, v := range order {
		orderWords[i] = strconv.Itoa(v)
		ids[i] = strconv.Itoa(int(c.IDs[i]))
	}
	path, old, middle := "fresh", "-", "-"
	if c.Old != 0 {
		old = "71"
	}
	if c.Middle != 0 {
		middle = "73"
	}
	switch {
	case c.Old >= c.Middle && c.Old >= len(order):
		path, old = "old", "-1"
	case c.Middle > c.Old && c.Middle >= len(order):
		path, middle = "middle", "-1"
	}
	w := strings.Join([]string{path, old, middle, strings.Join(orderWords, ","), strings.Join(ids, ",")}, "/")
	return w + "|" + w
}

func main() {
	f, err := os.CreateTemp("", "golean-sais-recurse-*.gob")
	must(err)
	defer os.Remove(f.Name())
	buf := bufio.NewWriter(f)
	enc := gob.NewEncoder(buf)
	compare := func(label string, rows []fixture) {
		var input bytes.Buffer
		for i := range rows {
			c := &rows[i]
			c.Want = oracle(*c)
			fmt.Fprint(&input, c.Middle, " ", c.Old)
			for _, v := range c.IDs {
				fmt.Fprint(&input, " ", v)
			}
			fmt.Fprintln(&input)
			must(enc.Encode(*c))
		}
		for i, got := range check.LeanRows("godiff-suffixarray-recurse", len(rows), &input) {
			if got != rows[i].Want {
				log.Fatalf("%s row %+v yielded %q", label, rows[i], got)
			}
		}
		fmt.Printf("%s: %d recursive suffix rows\n", label, len(rows))
	}
	var fixed []fixture
	for n := 2; n <= 8; n++ {
		for code := range 1 << n {
			if code != 0 && n == 2 || code == (1<<n)-1 {
				continue
			}
			ids := make([]byte, n)
			for i := range ids {
				ids[i] = byte(code >> i & 1)
			}
			for _, sizes := range [][2]int{{0, 0}, {n - 1, n - 1}, {n, n}, {n, n - 1}, {n - 1, n}, {2 * n, n}, {n, 2 * n}} {
				fixed = append(fixed, fixture{ids, sizes[0], sizes[1], ""})
			}
		}
	}
	compare("fixed", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		r := rand.New(rand.NewSource(seed))
		for block := range 4 {
			rows := make([]fixture, 5000)
			for i := range rows {
				n := 2 + r.Intn(43)
				bins := 1 + r.Intn(min(9, n-1))
				ids := make([]byte, n)
				for j := range ids {
					if j < bins {
						ids[j] = byte(j)
					} else {
						ids[j] = byte(r.Intn(bins))
					}
				}
				r.Shuffle(n, func(i, j int) { ids[i], ids[j] = ids[j], ids[i] })
				rows[i] = fixture{ids, r.Intn(2*n + 1), r.Intn(2*n + 1), ""}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(buf.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_SUFFIX_RECURSE", f.Name()))
	must(check.TestInPackage("index/suffixarray", "TestGoLeanSuffixRecurse", "difftest/index/suffixarray/recurse/testdata/recurse_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
