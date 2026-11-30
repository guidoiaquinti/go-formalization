package main

import (
	"bufio"
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	V    [8]int
	Want string
}

func oracle(c fixture) string {
	op, pos, esc, bits := c.V[0], c.V[1], c.V[2], c.V[3]
	position, nextEsc, check, walk := c.V[4], c.V[5], c.V[6], c.V[7]
	walked := bits / 4 % 2
	changedWalk := bits + 4*(walk-walked)
	changedCheck := bits - bits%4 + check
	return fmt.Sprintf("%d|%d|%d,%d,%d,%d|%d|%d,%d,%d,%d|%d|%d,%d,%d,%d|%t|%d,%d,%d,%d|0|true|true",
		op, pos, op, position, esc, bits, esc, op, pos, nextEsc, bits, bits%4,
		op, pos, esc, changedCheck, walked != 0, op, pos, esc, changedWalk)
}

func main() {
	f, err := os.CreateTemp("", "compiler-ir-mininode-*")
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
		for i, got := range check.LeanRows("godiff-compiler-ir-mininode", len(rows), &input) {
			if got != rows[i].Want {
				log.Fatalf("%s row %+v: Lean %q oracle %q", label, rows[i], got, rows[i].Want)
			}
			must(enc.Encode(rows[i]))
		}
		fmt.Printf("%s: %d Lean metadata rows matched independent oracle\n", label, len(rows))
	}
	var fixed []fixture
	for bits := range 256 {
		if bits%4 == 3 {
			continue
		}
		for tc := range 3 {
			for walk := range 2 {
				for p := range 4 {
					fixed = append(fixed, fixture{[8]int{bits % 4, p, bits * 257, bits, (p + 1) % 4, 65535 - bits*257, tc, walk}, ""})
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
				rows[i].V = [8]int{rng.Intn(4), rng.Intn(4), rng.Intn(1 << 16), 4*rng.Intn(64) + rng.Intn(3),
					rng.Intn(4), rng.Intn(1 << 16), rng.Intn(3), rng.Intn(2)}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(writer.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_COMPILER_MININODE", f.Name()))
	must(check.TestInPackage("cmd/compile/internal/ir", "TestGoLeanIRMiniNode", "difftest/cmd/compile/internal/ir/mininode/testdata/mininode_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
