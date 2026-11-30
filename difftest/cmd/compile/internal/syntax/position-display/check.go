package main

import (
	"bufio"
	"bytes"
	"cmp"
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
	V    [13]uint64
	Want string
}
type point struct {
	name      string
	line, col uint64
}

func description(p point) string {
	components := []string{p.name}
	if p.line == 0 && p.name == "" {
		return "<unknown position>"
	}
	if p.line != 0 {
		components = append(components, strconv.FormatUint(p.line, 10))
		if p.col != 0 {
			components = append(components, strconv.FormatUint(p.col, 10))
		}
	}
	return strings.Join(components, ":")
}

func oracle(c fixture) string {
	v := c.V
	sat := func(x uint64) uint64 { return min(x, 1<<30) }
	fileNames := []string{"", "main.go", "other.go", "other.go", "é.go"}
	parent := []uint64{0, 1, 1, 2, 0}
	x, y, u, w := sat(v[2]), sat(v[3]), sat(v[4]), sat(v[5])
	display := func(id, line, column uint64) (point, point) {
		if id >= 2 {
			line += x
			column += y
		}
		line, column = sat(line), sat(column)
		abs := point{fileNames[parent[id]], line, column}
		relative := point{fileNames[id], line, column}
		switch {
		case id == 0:
			relative.line, relative.col = 0, 0
		case id >= 2:
			relative.line, relative.col = 0, 0
			if u != 0 {
				relative.line = u + line - x
			}
			if w != 0 {
				relative.col = column
				if line == x {
					relative.col = w + column - y
				}
			}
		}
		return relative, abs
	}
	p, pAbs := display(v[0], v[6], v[7])
	q, qAbs := display(v[1], v[8], v[9])
	out := description(p)
	if p != pAbs {
		out += "[" + description(pAbs) + "]"
	}
	order := cmp.Or(cmp.Compare(p.name, q.name), cmp.Compare(pAbs.line, qAbs.line), cmp.Compare(pAbs.col, qAbs.col))
	var bLine, bCol uint64
	anchor := "0:0:0"
	trim := false
	switch v[0] {
	case 1:
		bLine, bCol, anchor, trim = 1, 1, "1:1:1", v[10] != 0
	case 2, 3, 4:
		bLine, bCol, trim = u, w, v[0] == 4 || v[0] == 2 && v[10] == 0
		anchor = fmt.Sprintf("%d:%d:%d", parent[v[0]], x, y)
	}
	names := []string{"", "main.go", "other.go", "é.go"}
	return fmt.Sprintf("%d|1:1:1:main.go:1:1:%t|%t|%s|%s|%d|%d|%t|%s|%s|%d",
		sat(v[11]), v[10] != 0, v[0] == 1, anchor, fileNames[v[0]], bLine, bCol, trim,
		description(point{names[v[12]], v[6], v[7]}), out, order)
}

func main() {
	f, err := os.CreateTemp("", "compiler-syntax-position-display-*")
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
		for i, got := range check.LeanRows("godiff-compiler-syntax-position-display", len(rows), &input) {
			if got != rows[i].Want {
				log.Fatalf("%s row %+v: Lean %q oracle %q", label, rows[i], got, rows[i].Want)
			}
			must(enc.Encode(rows[i]))
		}
		fmt.Printf("%s: %d Lean rows matched display oracle\n", label, len(rows))
	}
	coords := []uint64{0, 1, 12, 1<<30 - 1, 1 << 30, 1<<30 + 1}
	var fixed []fixture
	for first := range 5 {
		for second := range 5 {
			for i, coord := range coords {
				for j, offset := range coords {
					for trim := range 2 {
						fixed = append(fixed, fixture{V: [13]uint64{uint64(first), uint64(second), coord, coords[(i+1)%6], coords[j/2], coord,
							offset, coords[(j+1)%6], coords[(i+j)%6], coords[(i+j+1)%6], uint64(trim), coords[(j+3)%6], uint64((i + j) % 4)}})
					}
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
				v := &rows[i].V
				v[0], v[1], v[10], v[12] = uint64(rng.Intn(5)), uint64(rng.Intn(5)), uint64(rng.Intn(2)), uint64(rng.Intn(4))
				v[11] = uint64(rng.Int63n(1 << 32))
				for j := 2; j < 10; j++ {
					v[j] = uint64(rng.Int63n(1 << 31))
					if i%3 == 0 {
						v[j] = uint64(rng.Intn(12))
					}
				}
				if i%4 == 0 {
					v[6] = 0
				}
				if i%4 == 1 {
					v[7] = 0
				}
				if i%4 == 2 {
					v[8], v[9] = v[6], v[7]
				}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(writer.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_COMPILER_POSITION_DISPLAY", f.Name()))
	must(check.TestInPackage("cmd/compile/internal/syntax", "TestGoLeanPositionDisplay", "difftest/cmd/compile/internal/syntax/position-display/testdata/display_test.go"))
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
