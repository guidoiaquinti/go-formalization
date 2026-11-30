package main

import (
	"bufio"
	"encoding/gob"
	"fmt"
	"log"
	"maps"
	"math/rand"
	"os"
	"slices"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type entry struct{ Key, Value int32 }
type fixture struct {
	Left, Right   []entry
	Sharing, Mode int
	Want          string
}

func normalize(entries []entry) []entry {
	values := make(map[int32]int32)
	for _, e := range entries {
		values[e.Key] = e.Value
	}
	out := make([]entry, 0, len(values))
	for _, k := range slices.Sorted(maps.Keys(values)) {
		out = append(out, entry{k, values[k]})
	}
	return out
}

func observe(c fixture, left, right []entry) string {
	shared := c.Sharing != 0 || len(left) == 0 && len(right) == 0
	calls := make([]string, 0)
	result := "true"
	if !shared {
		for i := 0; i < min(len(left), len(right)); i++ {
			x, y := left[i], right[i]
			if x.Key != y.Key {
				result = "false"
				break
			}
			calls = append(calls, fmt.Sprintf("%d:%d", x.Value, y.Value))
			matches := x.Value == y.Value
			switch c.Mode {
			case 1:
				matches = x.Value&1 == y.Value&1
			case 2:
				matches = x.Value < y.Value
			case 3:
				result = "panic"
			}
			if result == "panic" {
				break
			}
			if !matches {
				result = "false"
				break
			}
		}
		if result == "true" && len(left) != len(right) {
			result = "false"
		}
	}
	nodeEquiv := result + ":" + strings.Join(calls, ",")
	treeEquiv := nodeEquiv
	if len(left) != len(right) {
		treeEquiv = "false:"
	}
	rendered := make([]string, len(left))
	for i, e := range left {
		rendered[i] = fmt.Sprintf("%d:%d", e.Key, e.Value)
	}
	equal := slices.Equal(left, right)
	return fmt.Sprintf("%t|%s|%t|%s|%s", equal, treeEquiv, equal, nodeEquiv, strings.Join(rendered, "; "))
}

func main() {
	f, err := os.CreateTemp("", "golean-abt-equality-*")
	must(err)
	defer os.Remove(f.Name())
	w := bufio.NewWriter(f)
	enc := gob.NewEncoder(w)
	compare := func(label string, rows []fixture) {
		var input strings.Builder
		for i := range rows {
			c := &rows[i]
			left, right := normalize(c.Left), normalize(c.Right)
			if c.Sharing != 0 {
				right = left
			}
			same, shared := 0, 0
			if c.Sharing == 1 {
				same = 1
			}
			if c.Sharing != 0 || len(left) == 0 && len(right) == 0 {
				shared = 1
			}
			c.Want = observe(*c, left, right)
			fmt.Fprintf(&input, "%d %d %d %d", same, shared, c.Mode, len(left))
			for i, e := range left {
				fmt.Fprintf(&input, " %d %d %d", e.Key, e.Value, i)
			}
			for i, e := range right {
				fmt.Fprintf(&input, " %d %d %d", e.Key, e.Value, i+len(left))
			}
			input.WriteByte('\n')
			must(enc.Encode(c))
		}
		for i, got := range check.LeanRows("godiff-compiler-abt-equality", len(rows), strings.NewReader(input.String())) {
			if got != rows[i].Want {
				log.Fatalf("%s row %d %+v got %q", label, i, rows[i], got)
			}
		}
		fmt.Printf("%s: %d compared rows\n", label, len(rows))
	}
	trees := [][]entry{nil, {{0, 0}}, {{0, 2}}, {{0, -1}, {7, 4}}, {{-5, 3}, {0, 1}}, {{7, 4}, {0, -1}}, {{0, 2}, {0, 3}}}
	var fixed []fixture
	for _, left := range trees {
		for _, right := range trees {
			for sharing := range 3 {
				for mode := range 4 {
					fixed = append(fixed, fixture{left, right, sharing, mode, ""})
				}
			}
		}
	}
	compare("fixed", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		r := rand.New(rand.NewSource(seed))
		randomTree := func() []entry {
			out := make([]entry, r.Intn(15))
			for i := range out {
				k := int32(r.Intn(17) - 8)
				if i%2 != 0 {
					k = int32(r.Int31()) * -1
				}
				out[i] = entry{k, int32(r.Intn(15) - 7)}
			}
			return out
		}
		for block := range 4 {
			rows := make([]fixture, 5000)
			for i := range rows {
				left, right := randomTree(), randomTree()
				if i%2 == 0 {
					right = slices.Clone(left)
					if i%4 == 0 && len(right) > 0 {
						right[r.Intn(len(right))].Value++
					}
					r.Shuffle(len(right), func(i, j int) { right[i], right[j] = right[j], right[i] })
				}
				rows[i] = fixture{left, right, r.Intn(3), r.Intn(4), ""}
			}
			compare(fmt.Sprintf("seed %d block %d", seed, block), rows)
		}
	}
	must(w.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_ABT_EQUALITY", f.Name()))
	must(check.TestInPackage("cmd/compile/internal/abt", "TestGoLeanABTEquality",
		"difftest/cmd/compile/internal/abt/equality/testdata/equality_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
