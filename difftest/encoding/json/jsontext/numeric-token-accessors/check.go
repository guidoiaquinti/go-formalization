package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math"
	"math/rand"
	"os"
	"strconv"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Kind, Flags int
	Word        uint64
	Raw, Want   string
}

func main() {
	var cases []fixture
	for _, value := range []float64{0, math.Copysign(0, -1), math.NaN(), math.Inf(1), math.Inf(-1), .5, -.5, 1.5, -1.5,
		float64(math.MaxFloat32), float64(math.MaxFloat32) + math.Ldexp(1, 103), math.SmallestNonzeroFloat32,
		1 << 53, 1 << 63, -(1 << 63), 1 << 64, math.MaxFloat64} {
		for _, probe := range []float64{value, math.Nextafter(value, math.Inf(1)), math.Nextafter(value, math.Inf(-1))} {
			for kind := range 4 {
				word := math.Float64bits(probe)
				if kind == 1 {
					word = uint64(math.Float32bits(float32(probe)))
				}
				for flags := range 4 {
					cases = append(cases, fixture{Kind: kind, Flags: flags, Word: word})
				}
			}
		}
	}
	for _, raw := range []string{"0", "-0", "0.0", "-0.00", "1", "-1", "1.5", "-0.5", "1e-1000", "-1e-1000",
		"1e400", "-1e400", "1e40", "-1e40", "9223372036854775807", "9223372036854775808", "-9223372036854775808",
		"-9223372036854775809", "18446744073709551615", "18446744073709551616", "18446744073709551616.0",
		"\"NaN\"", "\"Infinity\"", "\"-Infinity\"", "\"\\u004eaN\"", "\"nan\"", "\"0\"", "null", "true", "false", "{", "}", "[", "]"} {
		for kind := 4; kind <= 7; kind++ {
			for flags := range 4 {
				cases = append(cases, fixture{Kind: kind, Flags: flags, Raw: raw})
			}
		}
	}
	fixed := len(cases)
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for i := range 20_000 {
			c := fixture{Kind: i % 8, Word: random.Uint64(), Flags: random.Intn(4)}
			c.Raw = strconv.FormatInt(int64(random.Uint64()), 10)
			switch random.Intn(5) {
			case 0:
				c.Raw += fmt.Sprintf(".%03de%+d", random.Intn(1000), random.Intn(1000)-500)
			case 1:
				c.Raw = strconv.FormatUint(random.Uint64(), 10)
			case 2:
				c.Raw = []string{`"NaN"`, `"Infinity"`, `"-Infinity"`, `"other"`, `"\\-Infinity"`, "null", "true", "[", "}"}[random.Intn(9)]
			case 3:
				c.Raw += fmt.Sprintf("e%+d", random.Intn(1000)-500)
			}
			if c.Kind == 6 && i%10 == 6 {
				c.Raw = []string{"NaN", "Infinity", "-Infinity", "", "other"}[random.Intn(5)]
			}
			cases = append(cases, c)
		}
	}
	var input bytes.Buffer
	for _, c := range cases {
		fmt.Fprintf(&input, "%d %d %d", c.Kind, c.Word, c.Flags)
		for j := range len(c.Raw) {
			fmt.Fprintf(&input, " %d", c.Raw[j])
		}
		input.WriteByte('\n')
	}
	file, err := os.CreateTemp("", "golean-numeric-token-accessors")
	must(err)
	defer os.Remove(file.Name())
	defer file.Close()
	encoder := gob.NewEncoder(file)
	for i, lean := range check.LeanRows("godiff-jsontext-numeric-token-accessors", len(cases), &input) {
		c := cases[i]
		c.Want = lean
		must(encoder.Encode(c))
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_NUMERIC_TOKEN_ACCESSORS", file.Name()))
	must(check.TestInPackage("encoding/json/jsontext", "TestGoLeanNumericTokenAccessors",
		"difftest/encoding/json/jsontext/numeric-token-accessors/testdata/accessors_test.go"))
	fmt.Printf("%d numeric token accessor cases agree, including %d boundaries and seeds 17, 2718, 65537\n", len(cases), fixed)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
