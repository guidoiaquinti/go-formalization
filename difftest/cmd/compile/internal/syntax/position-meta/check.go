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
	V    [8]uint64
	Want string
}

func oracle(c fixture) string {
	base, aLine, aCol, relBaseLine, relBaseCol, line, col, trim := c.V[0], c.V[1], c.V[2], c.V[3], c.V[4], c.V[5], c.V[6], c.V[7]
	saturate := func(x uint64) uint64 { return min(x, 1<<30) }
	aLine, aCol, relBaseLine, relBaseCol = saturate(aLine), saturate(aCol), saturate(relBaseLine), saturate(relBaseCol)
	if base >= 2 {
		line += aLine
		col += aCol
	}
	line, col = saturate(line), saturate(col)
	position := fmt.Sprintf("%d:%d:%d", base, line, col)
	names := [5]string{"", "original.go", "mapped.go", "nested.go", "detached.go"}
	file := [5]uint64{0, 1, 1, 1, 0}[base]
	relLine, relCol := line, col
	switch {
	case base == 0:
		relLine, relCol = 0, 0
	case base >= 2:
		relLine, relCol = 0, 0
		if relBaseLine != 0 {
			relLine = relBaseLine + line - aLine
		}
		if relBaseCol != 0 {
			relCol = col
			if line == aLine {
				relCol = relBaseCol + col - aCol
			}
		}
	}
	baseWire := func(id, anchor uint64, trimmed bool) string {
		return fmt.Sprintf("%d:%d:%d:%s:%d:%d:%t", anchor, aLine, aCol, names[id], relBaseLine, relBaseCol, trimmed)
	}
	n := func(n uint64) string { return strconv.FormatUint(n, 10) }
	return strings.Join([]string{position, position, strconv.FormatBool(line > 0), n(base), n(line), n(col), n(file),
		names[base], n(relLine), n(relCol), "1:1:1:original.go:1:1:false",
		strings.Join([]string{baseWire(2, 1, trim != 0), baseWire(3, 2, trim == 0), baseWire(4, 0, false)}, "/")}, "|")
}

func main() {
	f, err := os.CreateTemp("", "compiler-syntax-position-meta-*")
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
		for i, got := range check.LeanRows("godiff-compiler-syntax-position-meta", len(rows), &input) {
			if got != rows[i].Want {
				log.Fatalf("%s row %+v: Lean %q oracle %q", label, rows[i], got, rows[i].Want)
			}
			must(enc.Encode(rows[i]))
		}
		fmt.Printf("%s: %d Lean rows matched independent position oracle\n", label, len(rows))
	}
	coords := []uint64{0, 1, 19, 1<<30 - 1, 1 << 30, 1<<30 + 1}
	var fixed []fixture
	for base := range 5 {
		for a, anchor := range coords {
			for b, rel := range coords {
				for d, delta := range coords {
					fixed = append(fixed, fixture{[8]uint64{uint64(base), anchor, coords[(a+2)%6], rel,
						coords[(b+4)%6], delta, coords[(d+1)%6], uint64(d % 2)}, ""})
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
				row := &rows[i].V
				row[0], row[7] = uint64(rng.Intn(5)), uint64(rng.Intn(2))
				for j := 1; j < 7; j++ {
					row[j] = uint64(rng.Int63n(1 << 31))
					if i%3 == 0 {
						row[j] = uint64(rng.Intn(100))
					}
				}
				if i%2 == 0 {
					row[5] = 0
				}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(writer.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_COMPILER_SYNTAX_POSITIONS", f.Name()))
	must(check.TestInPackage("cmd/compile/internal/syntax", "TestGoLeanSyntaxPositionMetadata", "difftest/cmd/compile/internal/syntax/position-meta/testdata/position_test.go"))
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
