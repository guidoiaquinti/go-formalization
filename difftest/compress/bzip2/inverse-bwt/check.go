package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"math/rand/v2"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type testCase struct {
	Data   []byte
	Origin int
	Want   string
}

// spec pairs each position in the sorted column with its original index,
// keeping equal bytes in original order.
func spec(tc testCase) string {
	permutation := make([]int, len(tc.Data))
	for i := range permutation {
		permutation[i] = i
	}
	slices.SortStableFunc(permutation, func(a, b int) int { return int(tc.Data[a]) - int(tc.Data[b]) })
	words := make([]string, len(tc.Data))
	var changes []string
	for i, original := range permutation {
		words[i] = strconv.FormatUint(uint64(original<<8|int(tc.Data[i])), 10)
		value := tc.Data[original]
		if i+1 == len(permutation) || tc.Data[permutation[i+1]] != value {
			changes = append(changes, fmt.Sprintf("%d:%d", value, i+1))
		}
	}
	return fmt.Sprintf("%d|%s|%s", permutation[tc.Origin], strings.Join(words, ","), strings.Join(changes, ","))
}

func run() error {
	var input bytes.Buffer
	var cases []testCase
	add := func(tc testCase) {
		fmt.Fprint(&input, tc.Origin)
		for _, b := range tc.Data {
			fmt.Fprintf(&input, " %d", b)
		}
		fmt.Fprintln(&input)
		tc.Want = spec(tc)
		cases = append(cases, tc)
	}
	for value := range 256 {
		add(testCase{Data: []byte{byte(value)}})
	}
	for _, data := range [][]byte{[]byte("nnbaaa"), []byte("aaaa"), {255, 0, 255, 1}} {
		for origin := range data {
			add(testCase{Data: data, Origin: origin})
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			data := make([]byte, 1+random.IntN(32))
			alphabet := []int{2, 8, 256}[random.IntN(3)]
			for i := range data {
				data[i] = byte(random.IntN(alphabet))
			}
			add(testCase{Data: data, Origin: random.IntN(len(data))})
		}
	}
	for i, got := range check.LeanRows("godiff-bzip2-inverse-bwt", len(cases), &input) {
		if got != cases[i].Want {
			return fmt.Errorf("case %d %+v: Lean returned %q", i, cases[i], got)
		}
	}
	file, err := os.CreateTemp("", "golean-bzip2-inverse-bwt-*.json")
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
	if err := os.Setenv("GOLEAN_BZIP2_INVERSE_BWT_CASES", file.Name()); err != nil {
		return err
	}
	const fixture = "difftest/compress/bzip2/inverse-bwt/testdata/inverse_bwt_test.go"
	if err := check.TestInPackage("compress/bzip2", "TestGoLeanInverseBWT", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched inverse BWT table construction on %d blocks\n", len(cases))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
