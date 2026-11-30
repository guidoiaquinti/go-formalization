package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type span struct {
	Start, Size int
}

type fixture struct {
	Shared bool
	X, Y   span
	Want   string
}

func expected(c fixture) string {
	if c.Shared {
		for i := range c.X.Size {
			j := c.X.Start + i - c.Y.Start
			if 0 <= j && j < c.Y.Size {
				return fmt.Sprintf("true %t", i != j)
			}
		}
	}
	return "false false"
}

func main() {
	views := []span{{Start: -1}}
	for start := 0; start <= 8; start++ {
		for size := 0; size+start <= 8; size++ {
			views = append(views, span{start, size})
		}
	}
	var cases []fixture
	for _, shared := range []bool{false, true} {
		for _, x := range views {
			for _, y := range views {
				cases = append(cases, fixture{Shared: shared, X: x, Y: y})
			}
		}
	}
	fixed := len(cases)
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		makeSpan := func() span {
			left := random.Intn(513)
			right := random.Intn(513)
			return span{min(left, right), max(left, right) - min(left, right)}
		}
		for i := range 20_000 {
			x, y := makeSpan(), makeSpan()
			if i%4 == 0 {
				y.Start = x.Start
				y.Size = min(y.Size, 512-y.Start)
			}
			cases = append(cases, fixture{Shared: i%3 != 0, X: x, Y: y})
		}
	}

	var input bytes.Buffer
	for _, c := range cases {
		shared := 0
		if c.Shared {
			shared = 1
		}
		fmt.Fprintln(&input, shared, c.X.Start, c.X.Size, c.Y.Start, c.Y.Size)
	}
	file, err := os.CreateTemp("", "golean-crypto-slice-alias")
	must(err)
	defer os.Remove(file.Name())
	defer file.Close()
	encoder := gob.NewEncoder(file)
	for i, lean := range check.LeanRows("godiff-crypto-fips140-alias-overlap", len(cases), &input) {
		c := cases[i]
		c.Want = expected(c)
		if lean != c.Want {
			log.Fatalf("case %+v: Lean got %q", c, lean)
		}
		must(encoder.Encode(c))
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_CRYPTO_SLICE_ALIAS", file.Name()))
	must(check.TestInPackage("crypto/internal/fips140/alias", "TestGoLeanOverlap",
		"difftest/crypto/internal/fips140/alias/overlap/testdata/overlap_test.go"))
	fmt.Printf("%d slice pairs agree, including %d exhaustive short cases and seeds 17, 2718, 65537\n", len(cases), fixed)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
