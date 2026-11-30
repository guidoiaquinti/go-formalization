package main

import (
	"bufio"
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Old, Mask, Quota, Mark int
	Methods, Embeds        []int
	Want                   string
}

func list(values []int) string {
	out := make([]string, len(values))
	for i, x := range values {
		out[i] = strconv.Itoa(x)
	}
	return strings.Join(out, ",")
}

func oracle(c fixture) string {
	identity := 2
	if len(c.Methods)+len(c.Embeds) == 0 {
		identity = 1
	}
	var sorted, receivers []int
	for _, id := range []int{2, 3, 1} {
		if slices.Contains(c.Methods, id) {
			sorted = append(sorted, id)
			if c.Mask&(1<<(id-1)) != 0 {
				receivers = append(receivers, 3)
			} else {
				receivers = append(receivers, identity)
			}
		}
	}
	method, embedding, named := 0, 0, 0
	if len(sorted) > 0 {
		method = sorted[c.Quota%len(sorted)]
	}
	if len(c.Embeds) > 0 {
		embedding = c.Embeds[c.Quota%len(c.Embeds)]
		named = [5]int{0, 1, 2, 0, 1}[embedding]
	}
	return fmt.Sprintf("%d:%d:false:%t|%d:%d:%s:%s:%s|%d:%d:%d:%s", identity, identity, c.Mark != 0 && identity != 1,
		len(sorted), method, list(sorted[:min(len(sorted), c.Quota)]), list(sorted), list(receivers),
		len(c.Embeds), embedding, named, list(c.Embeds[:min(len(c.Embeds), c.Quota)]))
}

func orders(maxID, limit int) [][]int {
	rows := [][]int{{}}
	for _, size := range []int{1, 2, 3} {
		if size > limit {
			break
		}
		for _, prefix := range slices.Clone(rows) {
			if len(prefix) != size-1 {
				continue
			}
			for id := 1; id <= maxID; id++ {
				if !slices.Contains(prefix, id) {
					rows = append(rows, append(slices.Clone(prefix), id))
				}
			}
		}
	}
	return rows
}

func main() {
	f, err := os.CreateTemp("", "golean-interface-meta-*.gob")
	must(err)
	defer os.Remove(f.Name())
	buf := bufio.NewWriter(f)
	enc := gob.NewEncoder(buf)
	var rows []fixture
	for old := range 2 {
		for _, m := range orders(3, 3) {
			for _, e := range orders(4-2*old, 2) {
				for mask := range 8 {
					supported := 0
					for _, id := range m {
						supported |= 1 << (id - 1)
					}
					if mask&^supported != 0 {
						continue
					}
					for quota := range 5 {
						for mark := range 2 {
							rows = append(rows, fixture{old, mask, quota, mark, m, e, ""})
						}
					}
				}
			}
		}
	}
	var input bytes.Buffer
	for i := range rows {
		c := &rows[i]
		c.Want = oracle(*c)
		must(enc.Encode(*c))
		fmt.Fprint(&input, c.Old, " ", c.Mask, " ", c.Quota, " ", c.Mark, " ", len(c.Methods))
		for _, values := range [][]int{c.Methods, c.Embeds} {
			for _, v := range values {
				fmt.Fprint(&input, " ", v)
			}
		}
		fmt.Fprintln(&input)
	}
	for i, got := range check.LeanRows("godiff-go-types-interface-metadata", len(rows), &input) {
		if got != rows[i].Want {
			log.Fatalf("row %+v yielded %q", rows[i], got)
		}
	}
	fmt.Printf("%d exhaustive interface metadata rows\n", len(rows))
	must(buf.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_INTERFACE_METADATA", f.Name()))
	must(check.TestInPackage("go/types", "TestGoLeanInterfaceMetadata", "difftest/go/types/interface-meta/testdata/interface_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
