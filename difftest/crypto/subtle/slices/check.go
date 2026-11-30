package main

import (
	"bytes"
	"crypto/subtle"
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
	Shared, Copy bool
	Left, Right  []byte
	X, Y         span
	Want         string
}

func asBit(value bool) int {
	if value {
		return 1
	}
	return 0
}

func view(backing []byte, s span) []byte {
	return backing[s.Start : s.Start+s.Size]
}

func expected(c fixture) string {
	left := bytes.Clone(c.Left)
	right := bytes.Clone(c.Right)
	yBacking := right
	if c.Shared {
		yBacking = left
	}
	x, y := view(left, c.X), view(yBacking, c.Y)
	equal := asBit(bytes.Equal(x, y))
	status := "ok"
	if len(x) != len(y) {
		status = "panic"
	} else if c.Copy {
		original := bytes.Clone(y)
		gap := c.X.Start - c.Y.Start
		for i := range x {
			index := i
			if c.Shared && gap > 0 {
				index %= gap
			}
			x[i] = original[index]
		}
	}
	return fmt.Sprintf("%d %s x%x%x", equal, status, left, right)
}

func observe(f func()) (result string) {
	defer func() {
		if issue := recover(); issue != nil {
			if issue != "subtle: slices have different lengths" {
				panic(issue)
			}
			result = "panic"
		}
	}()
	f()
	return "ok"
}

func main() {
	var short []span
	for start := 0; start <= 6; start++ {
		for size := 0; size+start <= 6; size++ {
			short = append(short, span{start, size})
		}
	}
	var cases []fixture
	for _, shared := range []bool{false, true} {
		for _, copy := range []bool{false, true} {
			for _, x := range short {
				for _, y := range short {
					cases = append(cases, fixture{Shared: shared, Copy: copy, X: x, Y: y,
						Left: []byte{0, 17, 34, 51, 68, 85}, Right: []byte{0, 136, 34, 51, 170, 85}})
				}
			}
		}
	}
	cases = append(cases, fixture{}, fixture{Copy: true})
	fixed := len(cases)
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for i := range 20_000 {
			size := random.Intn(65)
			c := fixture{Shared: i%3 != 0, Copy: i%2 == 0, Left: make([]byte, size), Right: make([]byte, size)}
			random.Read(c.Left)
			random.Read(c.Right)
			c.X.Start, c.Y.Start = random.Intn(size+1), random.Intn(size+1)
			c.X.Size, c.Y.Size = random.Intn(size+1-c.X.Start), random.Intn(size+1-c.Y.Start)
			if i%3 != 1 {
				c.X.Size = min(c.X.Size, size-c.Y.Start)
				c.Y.Size = c.X.Size
			}
			if !c.Shared && c.X.Size == c.Y.Size && i%5 == 0 {
				copy(view(c.Right, c.Y), view(c.Left, c.X))
			}
			cases = append(cases, c)
		}
	}

	var input bytes.Buffer
	for _, c := range cases {
		fmt.Fprint(&input, asBit(c.Shared), " ", asBit(c.Copy), " ", c.X.Start, " ", c.X.Size,
			" ", c.Y.Start, " ", c.Y.Size, " ", len(c.Left))
		for _, data := range [][]byte{c.Left, c.Right} {
			for _, value := range data {
				fmt.Fprint(&input, " ", value)
			}
		}
		input.WriteByte('\n')
	}
	file, err := os.CreateTemp("", "golean-crypto-subtle-slices")
	must(err)
	defer os.Remove(file.Name())
	defer file.Close()
	encoder := gob.NewEncoder(file)
	for i, lean := range check.LeanRows("godiff-crypto-subtle-slices", len(cases), &input) {
		c := cases[i]
		c.Want = expected(c)
		left := bytes.Clone(c.Left)
		right := bytes.Clone(c.Right)
		yBacking := right
		if c.Shared {
			yBacking = left
		}
		x, y := view(left, c.X), view(yBacking, c.Y)
		equal := subtle.ConstantTimeCompare(x, y)
		status := observe(func() { subtle.ConstantTimeCopy(asBit(c.Copy), x, y) })
		goResult := fmt.Sprintf("%d %s x%x%x", equal, status, left, right)
		if lean != c.Want || goResult != c.Want {
			log.Fatalf("case %+v: Lean %q, Go %q", c, lean, goResult)
		}
		must(encoder.Encode(c))
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_CRYPTO_SUBTLE_SLICES", file.Name()))
	must(check.TestInPackage("crypto/internal/fips140/subtle", "TestGoLeanSubtleSlices",
		"difftest/crypto/subtle/slices/testdata/slices_test.go"))
	fmt.Printf("%d slice cases agree, including %d boundaries and seeds 17, 2718, 65537\n", len(cases), fixed)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
