package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"
	"strconv"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

const fixtureFile = "difftest/crypto/internal/fips140/subtle/less-or-eq-bytes/testdata/less_or_eq_bytes_test.go"

type fixture struct {
	X, Y []byte
	Want int
}

func expected(c fixture) int {
	if len(c.X) == len(c.Y) && bytes.Compare(c.X, c.Y) <= 0 {
		return 1
	}
	return 0
}

func main() {
	cases := []fixture{{}, {X: []byte{0}}, {Y: []byte{0}}}
	for x := range 256 {
		for y := range 256 {
			cases = append(cases, fixture{X: []byte{byte(x)}, Y: []byte{byte(y)}})
		}
	}
	for _, n := range []int{7, 8, 9, 15, 16, 17, 24, 25} {
		left := bytes.Repeat([]byte{0xff}, n)
		for i := range left {
			right := bytes.Clone(left)
			right[i] = 0xfe
			cases = append(cases, fixture{X: left, Y: right}, fixture{X: right, Y: left})
			for j := i + 1; j < n; j++ {
				a, b := bytes.Clone(left), bytes.Clone(right)
				a[j] = 0
				cases = append(cases, fixture{X: a, Y: b}, fixture{X: b, Y: a})
			}
		}
	}
	fixed := len(cases)
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for i := range 20_000 {
			x := make([]byte, random.Intn(65))
			ySize := len(x)
			if i%5 == 0 {
				ySize = random.Intn(65)
			}
			y := make([]byte, ySize)
			random.Read(x)
			random.Read(y)
			if i%3 != 0 && len(x) == len(y) {
				copy(y, x)
				if len(y) > 0 && i%3 == 1 {
					y[random.Intn(len(y))] ^= 128
				}
			}
			cases = append(cases, fixture{X: x, Y: y})
		}
	}

	var input bytes.Buffer
	for _, c := range cases {
		fmt.Fprint(&input, len(c.X))
		for _, value := range [][]byte{c.X, c.Y} {
			for _, b := range value {
				fmt.Fprint(&input, " ", b)
			}
		}
		input.WriteByte('\n')
	}
	file, err := os.CreateTemp("", "golean-crypto-less-or-eq-bytes")
	must(err)
	defer os.Remove(file.Name())
	defer file.Close()
	encoder := gob.NewEncoder(file)
	for i, lean := range check.LeanRows("godiff-crypto-less-or-eq-bytes", len(cases), &input) {
		c := cases[i]
		c.Want = expected(c)
		if lean != strconv.Itoa(c.Want) {
			log.Fatalf("case %x <= %x: Lean got %q, want %d", c.X, c.Y, lean, c.Want)
		}
		must(encoder.Encode(c))
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_CRYPTO_LESS_OR_EQ_BYTES", file.Name()))
	test := check.TestInPackage
	if check.SourceFallback() {
		test = check.TestInPackageWithoutIntrinsics
	}
	must(test("crypto/internal/fips140/subtle", "TestGoLeanLessOrEqBytes", fixtureFile))
	fmt.Printf("%d byte order cases agree, including %d boundaries and seeds 17, 2718, 65537 (intrinsics disabled: %t)\n",
		len(cases), fixed, check.SourceFallback())
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
