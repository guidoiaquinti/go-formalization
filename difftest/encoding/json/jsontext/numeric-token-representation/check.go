package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math"
	"math/rand"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Wide   uint64
	Narrow uint32
	Raw    []byte
	Want   string
}

func main() {
	raws := [][]byte{nil, []byte("0"), []byte("null"), []byte(`"NaN"`), []byte{0, 0xff, 3}}
	var cases []fixture
	for exp := range 2048 {
		for _, sign := range []uint64{0, 1 << 63} {
			for _, mantissa := range []uint64{0, 1, 1 << 51, (1 << 52) - 1} {
				wide := sign | uint64(exp)<<52 | mantissa
				narrow := uint32(sign>>32) | uint32(exp%256)<<23 | uint32(mantissa)%(1<<23)
				cases = append(cases, fixture{Wide: wide, Narrow: narrow, Raw: raws[len(cases)%len(raws)]})
			}
		}
	}
	for _, key := range []float64{0, 1, -1, 0.5, -0.5, math.MaxFloat32, math.MaxFloat64, 1 << 63, -(1 << 63), 1 << 64} {
		for _, value := range []float64{key, math.Nextafter(key, math.Inf(1)), math.Nextafter(key, math.Inf(-1))} {
			cases = append(cases, fixture{Wide: math.Float64bits(value), Narrow: math.Float32bits(float32(value)), Raw: []byte("-0")})
		}
	}
	fixed := len(cases)
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for range 20_000 {
			raw := make([]byte, random.Intn(24))
			_, err := random.Read(raw)
			must(err)
			cases = append(cases, fixture{Wide: random.Uint64(), Narrow: random.Uint32(), Raw: raw})
		}
	}
	var input bytes.Buffer
	for _, c := range cases {
		fmt.Fprintf(&input, "%d %d", c.Wide, c.Narrow)
		for _, value := range c.Raw {
			fmt.Fprintf(&input, " %d", value)
		}
		input.WriteByte('\n')
	}
	file, err := os.CreateTemp("", "golean-jsontext-number-rep")
	must(err)
	defer os.Remove(file.Name())
	defer file.Close()
	encoder := gob.NewEncoder(file)
	for i, lean := range check.LeanRows("godiff-jsontext-numeric-token-representation", len(cases), &input) {
		c := cases[i]
		c.Want = lean
		must(encoder.Encode(c))
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_JSONTEXT_NUMERIC_TOKEN_REPRESENTATION", file.Name()))
	must(check.TestInPackage("encoding/json/jsontext", "TestGoLeanNumericTokenRepresentation",
		"difftest/encoding/json/jsontext/numeric-token-representation/testdata/number_representation_test.go"))
	fmt.Printf("%d numeric token representation cases agree, including %d boundaries and seeds 17, 2718, 65537\n", len(cases), fixed)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
