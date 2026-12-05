package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type testCase struct {
	Count, Map, Want string
}

func spec(count, mapText string) string {
	n, err := strconv.ParseInt(count, 10, 0)
	if err != nil || n < 0 {
		return "header"
	}
	var tokens []string
	if mapText != "" {
		tokens = strings.Split(mapText, ",")
	}
	if len(tokens)%2 != 0 || n != int64(len(tokens)/2) {
		return "header"
	}
	var pairs []string
	for i := 0; i < len(tokens); i += 2 {
		offset, e1 := strconv.ParseInt(tokens[i], 10, 64)
		length, e2 := strconv.ParseInt(tokens[i+1], 10, 64)
		if e1 != nil || e2 != nil {
			return "header"
		}
		pairs = append(pairs, fmt.Sprintf("%d:%d", offset, length))
	}
	return "ok|" + strings.Join(pairs, ",")
}

func run() error {
	var input bytes.Buffer
	var cases []testCase
	add := func(count, mapText string) {
		fmt.Fprintf(&input, "%d\t%s\t%s\n", strconv.IntSize, count, mapText)
		cases = append(cases, testCase{count, mapText, spec(count, mapText)})
	}
	for _, count := range []string{"", "0", "-0", "-1", "+1", "1", "2", "2147483648", "4611686018427387904", "9223372036854775807", "9223372036854775808"} {
		for _, mapText := range []string{"", ",", "0,0", "-9223372036854775808,+9223372036854775807", "9223372036854775808,0", "1,2,3", "1,2,3,4", "1, 2"} {
			add(count, mapText)
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			n := random.IntN(10)
			tokens := make([]string, 2*n)
			for i := range tokens {
				tokens[i] = strconv.FormatInt(int64(random.Uint64()), 10)
			}
			count := strconv.Itoa(n)
			switch random.IntN(5) {
			case 0:
				count = strconv.FormatInt(int64(random.Uint64()), 10)
			case 1:
				if len(tokens) > 0 {
					tokens = tokens[:len(tokens)-1]
				}
			case 2:
				if len(tokens) > 0 {
					tokens[random.IntN(len(tokens))] += "x"
				}
			}
			add(count, strings.Join(tokens, ","))
		}
	}
	for i, got := range check.LeanRows("godiff-tar-gnu-sparse-map-0x1", len(cases), &input) {
		if got != cases[i].Want {
			return fmt.Errorf("case %d %+v: Lean returned %q", i, cases[i], got)
		}
	}
	file, err := os.CreateTemp("", "golean-tar-gnu-sparse-0x1-*.json")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	encodeErr := json.NewEncoder(file).Encode(cases)
	closeErr := file.Close()
	if encodeErr != nil {
		return encodeErr
	}
	if closeErr != nil {
		return closeErr
	}
	if err := os.Setenv("GOLEAN_TAR_SPARSE_0X1_CASES", file.Name()); err != nil {
		return err
	}
	const fixture = "difftest/archive/tar/gnu-sparse-map-0x1/testdata/gnu_sparse_map_test.go"
	if err := check.TestInPackage("archive/tar", "TestGoLeanGNUSparseMap0x1", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched GNU sparse map parsing on %d cases\n", len(cases))
	return nil
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
