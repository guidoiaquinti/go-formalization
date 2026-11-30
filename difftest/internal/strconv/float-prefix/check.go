package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math"
	"math/rand"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Input, Prefix string
	Want          string
}

func lowerASCII(input string) string {
	out := []byte(input)
	for i, value := range out {
		if index := strings.IndexByte("ABCDEFGHIJKLMNOPQRSTUVWXYZ", value); index >= 0 {
			out[i] = "abcdefghijklmnopqrstuvwxyz"[index]
		}
	}
	return string(out)
}

func expected(c fixture) string {
	input := lowerASCII(c.Input)
	n := 0
	for n < min(len(input), len(c.Prefix)) && input[n] == c.Prefix[n] {
		n++
	}
	const nanBits = uint64(0x7ff8000000000001)
	if strings.HasPrefix(input, "nan") {
		return fmt.Sprintf("%d %d 3 true", n, nanBits)
	}
	signed, sign := 0, 1
	if strings.HasPrefix(input, "+") || strings.HasPrefix(input, "-") {
		if input[0] == '-' {
			sign = -1
		}
		signed, input = 1, input[1:]
	}
	for _, prefix := range []string{"infinity", "inf"} {
		if strings.HasPrefix(input, prefix) {
			return fmt.Sprintf("%d %d %d true", n, math.Float64bits(math.Inf(sign)), signed+len(prefix))
		}
	}
	return fmt.Sprintf("%d 0 0 false", n)
}

func main() {
	var cases []fixture
	for _, spelling := range []string{"infinity", "nan"} {
		for variants := range 1 << len(spelling) {
			mixed := []byte(spelling)
			for i := range mixed {
				if variants&(1<<i) != 0 {
					mixed[i] -= 32
				}
			}
			for _, sign := range []string{"", "+", "-"} {
				for n := 0; n <= len(mixed); n++ {
					for _, tail := range []string{"", "!", "\xff"} {
						cases = append(cases, fixture{Input: sign + string(mixed[:n]) + tail, Prefix: spelling})
					}
				}
			}
		}
	}
	for a := range 256 {
		for _, b := range []byte{byte(a), byte(a + 32), 0, 255} {
			cases = append(cases, fixture{Input: string([]byte{byte(a), 'A'}), Prefix: string([]byte{b, 'a'})})
		}
	}
	fixed := len(cases)
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for i := range 20_000 {
			raw := make([]byte, random.Intn(25))
			random.Read(raw)
			original := string(raw)
			prefix := lowerASCII(original)
			if i%2 == 0 {
				prefix = prefix[:random.Intn(len(prefix)+1)] + "a"
			}
			cases = append(cases, fixture{Input: original, Prefix: prefix})
		}
	}

	var input bytes.Buffer
	for _, c := range cases {
		fmt.Fprint(&input, len(c.Input))
		for _, field := range []string{c.Input, c.Prefix} {
			for i := range len(field) {
				fmt.Fprint(&input, " ", field[i])
			}
		}
		input.WriteByte('\n')
	}
	file, err := os.CreateTemp("", "golean-strconv-float-prefix")
	must(err)
	defer os.Remove(file.Name())
	defer file.Close()
	encoder := gob.NewEncoder(file)
	for i, lean := range check.LeanRows("godiff-internal-strconv-float-prefix", len(cases), &input) {
		c := cases[i]
		c.Want = expected(c)
		if lean != c.Want {
			log.Fatalf("input %q, prefix %q: Lean got %q, want %q", c.Input, c.Prefix, lean, c.Want)
		}
		must(encoder.Encode(c))
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_STRCONV_FLOAT_PREFIX", file.Name()))
	must(check.TestInPackage("internal/strconv", "TestGoLeanFloatPrefix",
		"difftest/internal/strconv/float-prefix/testdata/export_test.go",
		"difftest/internal/strconv/float-prefix/testdata/float_prefix_test.go"))
	fmt.Printf("%d float-prefix cases agree, including %d boundaries and seeds 17, 2718, 65537\n", len(cases), fixed)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
