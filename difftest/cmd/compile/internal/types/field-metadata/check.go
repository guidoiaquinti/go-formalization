package main

import (
	"bufio"
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	V    [8]int
	Want string
}

func oracle(c fixture) string {
	flags, ty, offset, count, cap, index, write, tuple := c.V[0], c.V[1], c.V[2], c.V[3], c.V[4], c.V[5], c.V[6], c.V[7]
	width := [4]int{0, 1, 8, 8}[ty]
	state := func(bits int) string { return fmt.Sprintf("0:%d:sample:%d:%d:%d", ty, offset, width, bits) }
	ids := make([]string, count)
	for i := range ids {
		ids[i] = strconv.Itoa(i)
	}
	selected, child, selectedOff, name := "-", "-", "-", "-"
	if count > 0 {
		selected, child = strconv.Itoa(index), strconv.Itoa((ty+index)%4)
		selectedOff, name = strconv.Itoa(offset+16*index), "f"+selected
	} else {
		cap = 0
	}
	return strings.Join([]string{state(flags), strconv.Itoa(offset + width), strconv.FormatBool(flags%2 != 0),
		strconv.FormatBool(flags/2%2 != 0), state(flags - flags%2 + write), state(flags - 2*(flags/2%2) + 2*write),
		fmt.Sprintf("%t:%d:%s", count == 0, cap, strings.Join(ids, ",")), selected, fmt.Sprintf("%d:%d", count, count),
		fmt.Sprintf("%s:%d:%s", child, (ty+tuple)%4, child), selectedOff, name}, "|")
}

func main() {
	f, err := os.CreateTemp("", "compiler-type-field-metadata-*")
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
			for _, v := range c.V {
				fmt.Fprintf(&input, "%d ", v)
			}
			fmt.Fprintln(&input)
		}
		for i, got := range check.LeanRows("godiff-compiler-type-field-metadata", len(rows), &input) {
			if got != rows[i].Want {
				log.Fatalf("%s row %+v: Lean %q oracle %q", label, rows[i], got, rows[i].Want)
			}
			must(enc.Encode(rows[i]))
		}
		fmt.Printf("%s: %d Lean rows matched field oracle\n", label, len(rows))
	}
	var fixed []fixture
	for flags := range 256 {
		for ty := range 4 {
			for _, count := range []int{0, 1, 5} {
				for write := range 2 {
					fixed = append(fixed, fixture{[8]int{flags, ty, 8 * (flags % 10), count, count + 2, max(0, count-1), write, flags % 2}, ""})
				}
			}
		}
	}
	for start := 0; start < len(fixed); start += 2048 {
		compare("fixed", fixed[start:min(start+2048, len(fixed))])
	}
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for block := range 4 {
			rows := make([]fixture, 5000)
			for i := range rows {
				n := rng.Intn(9)
				rows[i].V = [8]int{rng.Intn(256), rng.Intn(4), 8 * rng.Intn(32), n, n + rng.Intn(6), rng.Intn(max(1, n)), rng.Intn(2), rng.Intn(2)}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(writer.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_COMPILER_TYPE_FIELDS", f.Name()))
	must(check.TestInPackage("cmd/compile/internal/types", "TestGoLeanTypeFields", "difftest/cmd/compile/internal/types/field-metadata/testdata/fields_test.go"))
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
