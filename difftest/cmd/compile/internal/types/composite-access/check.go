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
	Tag, Element, Direction int
	Bound                   int64
	Want                    string
}

func oracle(c fixture) string {
	flags := []string{"false", "false", "false", "false", "false", "false", "false", "false", "false", "-", "-", "-"}
	if c.Tag > 0 {
		flags[c.Tag-1] = "true"
	}
	if slices.Contains([]int{1, 3, 4, 6, 7}, c.Tag) {
		flags[9] = strconv.Itoa(c.Element)
	}
	switch c.Tag {
	case 3:
		flags[10] = strconv.FormatInt(c.Bound, 10)
	case 4:
		flags[11] = strconv.Itoa(c.Direction)
	}
	return strings.Join(flags, "|")
}

func main() {
	f, err := os.CreateTemp("", "compiler-type-composite-access-*")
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
			fmt.Fprintln(&input, c.Tag, c.Element, c.Bound, c.Direction)
		}
		for i, got := range check.LeanRows("godiff-compiler-type-composite-access", len(rows), &input) {
			if got != rows[i].Want {
				log.Fatalf("%s row %+v: Lean %q, oracle %q", label, rows[i], got, rows[i].Want)
			}
			must(enc.Encode(rows[i]))
		}
		fmt.Printf("%s: %d Lean rows matched metadata oracle\n", label, len(rows))
	}
	var fixed []fixture
	for tag := range 10 {
		for element := range 4 {
			for dir := 1; dir <= 3; dir++ {
				for _, bound := range []int64{0, 1, 2, 257, 65535} {
					fixed = append(fixed, fixture{tag, element, dir, bound, ""})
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
				rows[i] = fixture{rng.Intn(10), rng.Intn(4), 1 + rng.Intn(3), rng.Int63n(1 << 20), ""}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(writer.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_COMPILER_TYPE_COMPOSITES", f.Name()))
	must(check.TestInPackage("cmd/compile/internal/types", "TestGoLeanCompilerTypeComposites", "difftest/cmd/compile/internal/types/composite-access/testdata/composite_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
