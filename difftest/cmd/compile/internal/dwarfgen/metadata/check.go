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

type fixture struct {
	Sort              bool
	Parents, Children [][2]int64
	Query             [2]int64
	Entries           [][2]int64
	I, J              int
	Want              string
}

func containment(parents [][2]int64, children ...[2]int64) string {
	failure := slices.IndexFunc(children, func(child [2]int64) bool {
		return !slices.ContainsFunc(parents, func(parent [2]int64) bool {
			return parent[0] <= child[0] && parent[1] >= child[1]
		})
	})
	if failure < 0 {
		return "true|"
	}
	var b strings.Builder
	fmt.Fprintf(&b, "false|range [%d,%d) not contained in {", children[failure][0], children[failure][1])
	for _, p := range parents {
		fmt.Fprintf(&b, " [%d,%d)", p[0], p[1])
	}
	return b.String() + " }"
}

func sorted(c fixture) string {
	n := len(c.Entries)
	if n == 0 {
		return "0|0|-"
	}
	a, b := c.Entries[c.I], c.Entries[c.J]
	scope := cmp.Compare(a[0], b[0])
	offset := cmp.Or(scope, cmp.Compare(a[1], b[1]))
	cells := make([]string, n)
	for original, entry := range c.Entries {
		target := original
		switch original {
		case c.I:
			target = c.J
		case c.J:
			target = c.I
		}
		cells[target] = fmt.Sprintf("%d:%d:%d", original, entry[0], entry[1])
	}
	after := strings.Join(cells, ",")
	return fmt.Sprintf("%d|%d|%t|%t|%s|%s", n, n, scope < 0, offset < 0, after, after)
}

func main() {
	f, err := os.CreateTemp("", "golean-dwarf-metadata-*")
	must(err)
	defer os.Remove(f.Name())
	writer := bufio.NewWriter(f)
	enc := gob.NewEncoder(writer)
	compare := func(label string, fixtures []fixture) {
		var input bytes.Buffer
		for i := range fixtures {
			c := &fixtures[i]
			arrays := [][][2]int64{c.Entries}
			if c.Sort {
				c.Want = sorted(*c)
				fmt.Fprint(&input, 1, " ", c.I, " ", c.J)
			} else {
				c.Want = containment(c.Parents, c.Query) + "|" + containment(c.Parents, c.Children...)
				fmt.Fprint(&input, 0, " ", len(c.Parents), " ", c.Query[0], " ", c.Query[1])
				arrays = [][][2]int64{c.Parents, c.Children}
			}
			for _, values := range arrays {
				for _, pair := range values {
					fmt.Fprint(&input, " ", pair[0], " ", pair[1])
				}
			}
			fmt.Fprintln(&input)
		}
		for i, got := range check.LeanRows("godiff-compiler-dwarf-metadata", len(fixtures), &input) {
			c := fixtures[i]
			if got != c.Want {
				log.Fatalf("%s row %d %+v: Lean %q, oracle %q", label, i, c, got, c.Want)
			}
			must(enc.Encode(c))
		}
		fmt.Printf("%s: %d Lean and oracle rows\n", label, len(fixtures))
	}
	var fixed []fixture
	var ranges [][2]int64
	ends := []int64{0, 1, 2, 3, math.MaxInt64}
	for i, a := range ends {
		for _, b := range ends[i:] {
			ranges = append(ranges, [2]int64{a, b})
		}
	}
	for _, query := range ranges {
		fixed = append(fixed, fixture{Query: query})
		for _, a := range ranges {
			for _, b := range ranges {
				fixed = append(fixed, fixture{Query: query, Parents: [][2]int64{a, b}, Children: [][2]int64{a, query, b}})
			}
		}
	}
	fixed = append(fixed, fixture{Sort: true})
	for _, scope := range []int64{0, 1, math.MaxInt32} {
		for _, next := range []int64{0, 1, math.MaxInt32} {
			for _, off := range []int64{math.MinInt32, -1, 0, 1, math.MaxInt32} {
				for _, other := range []int64{math.MinInt32, -1, 0, 1, math.MaxInt32} {
					for i := range 2 {
						for j := range 2 {
							fixed = append(fixed, fixture{Sort: true, Entries: [][2]int64{{scope, off}, {next, other}}, I: i, J: j})
						}
					}
				}
			}
		}
	}
	compare("fixed", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		r := rand.New(rand.NewSource(seed))
		ranges := func(n int) [][2]int64 {
			x := make([][2]int64, n)
			for i := range x {
				a, b := int64(r.Intn(256)), int64(r.Intn(256))
				x[i] = [2]int64{min(a, b), max(a, b)}
			}
			return x
		}
		var batch []fixture
		for range 20000 {
			batch = append(batch, fixture{Query: ranges(1)[0], Parents: ranges(r.Intn(9)), Children: ranges(r.Intn(9))})
			entries := make([][2]int64, 1+r.Intn(8))
			for i := range entries {
				entries[i] = [2]int64{int64(r.Intn(4)), int64(int32(r.Uint32()))}
			}
			batch = append(batch, fixture{Sort: true, Entries: entries, I: r.Intn(len(entries)), J: r.Intn(len(entries))})
		}
		compare(fmt.Sprintf("seed %d", seed), batch)
	}
	must(writer.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_DWARF_METADATA", f.Name()))
	must(check.TestInPackage("cmd/compile/internal/dwarfgen", "TestGoLeanDwarfMetadata", "difftest/cmd/compile/internal/dwarfgen/metadata/testdata/metadata_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
