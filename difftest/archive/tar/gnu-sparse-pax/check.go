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
	Major, Minor, Name, Size, RealSize, Count, Map, Data string
	Length                                               int
	Want                                                 string
}

func parsePairs(tokens []string) string {
	var result []string
	for i := 0; i < len(tokens); i += 2 {
		a, e1 := strconv.ParseInt(tokens[i], 10, 64)
		b, e2 := strconv.ParseInt(tokens[i+1], 10, 64)
		if e1 != nil || e2 != nil {
			return "header"
		}
		result = append(result, fmt.Sprintf("%d:%d", a, b))
	}
	return "ok:" + strings.Join(result, ",")
}

func map1(data []byte) (string, int) {
	cursor := 0
	next := func() (string, bool) {
		i := bytes.IndexByte(data[cursor:], '\n')
		if i < 0 || (cursor+i)/512*512+512 > len(data) {
			return "", false
		}
		token := string(data[cursor : cursor+i])
		cursor += i + 1
		return token, true
	}
	consumed := func() int { return (cursor + 511) / 512 * 512 }
	first, ok := next()
	if !ok {
		return "unexpected EOF", len(data)
	}
	n, err := strconv.ParseInt(first, 10, 0)
	if err != nil || n < 0 || int(2*n) < int(n) {
		return "header", consumed()
	}
	var tokens []string
	for i := int64(0); i < 2*n; i++ {
		value, ok := next()
		if !ok {
			return "unexpected EOF", len(data)
		}
		tokens = append(tokens, value)
	}
	return parsePairs(tokens), consumed()
}

func spec(tc testCase) string {
	data := make([]byte, tc.Length)
	copy(data, tc.Data)
	direct, directOffset := map1(data)
	result, offset, name, size, format := "none", 0, "original", int64(7), 6
	v1 := tc.Major == "1" && tc.Minor == "0"
	v0 := (tc.Major == "0" && (tc.Minor == "0" || tc.Minor == "1")) ||
		(tc.Major == "" && tc.Minor == "" && tc.Map != "")
	if v0 || v1 {
		format = 4
		if tc.Name != "" {
			name = tc.Name
		}
		raw := tc.Size
		if raw == "" {
			raw = tc.RealSize
		}
		var err error
		if raw != "" {
			n, e := strconv.ParseInt(raw, 10, 64)
			err = e
			if e == nil {
				size = n
			}
		}
		switch {
		case err != nil:
			result = "header"
		case v1:
			result, offset = direct, directOffset
		default:
			count, err := strconv.ParseInt(tc.Count, 10, 0)
			var tokens []string
			if tc.Map != "" {
				tokens = strings.Split(tc.Map, ",")
			}
			if err != nil || count < 0 || len(tokens)%2 != 0 || count != int64(len(tokens)/2) {
				result = "header"
			} else {
				result = parsePairs(tokens)
			}
		}
	}
	return fmt.Sprintf("%s|%d|%s|%d|%s|%d|%d", direct, directOffset, result, offset, name, size, format)
}

func run() error {
	var input bytes.Buffer
	var cases []testCase
	add := func(tc testCase) {
		fmt.Fprintf(&input, "%d\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%d\n", strconv.IntSize, tc.Major, tc.Minor, tc.Name, tc.Size, tc.RealSize, tc.Count, tc.Map, strings.ReplaceAll(tc.Data, "\n", "|"), tc.Length)
		tc.Want = spec(tc)
		cases = append(cases, tc)
	}
	for _, length := range []int{0, 511, 512, 513, 1023, 1024, 1536} {
		add(testCase{Major: "1", Minor: "0", Data: "1\n" + strings.Repeat("0", 510) + "\n2\n", Length: length})
		add(testCase{Major: "1", Minor: "0", Data: "0\n", Length: length})
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			version := [][2]string{{"", ""}, {"0", "0"}, {"0", "1"}, {"1", "0"}, {"2", "0"}, {"", "1"}}[random.IntN(6)]
			count := random.IntN(7)
			tokens := make([]string, 2*count)
			for i := range tokens {
				tokens[i] = strconv.FormatInt(int64(random.Uint64()), 10)
			}
			tc := testCase{Major: version[0], Minor: version[1], Name: []string{"", "renamed"}[random.IntN(2)],
				Size: []string{"", "-7", "oops"}[random.IntN(3)], RealSize: []string{"", "12", "oops"}[random.IntN(3)],
				Count: strconv.Itoa(count), Map: strings.Join(tokens, ","), Length: []int{0, 511, 512, 1024}[random.IntN(4)]}
			if len(tokens) > 0 && random.IntN(4) == 0 {
				tokens[random.IntN(len(tokens))] += "x"
			}
			tc.Data = tc.Count + "\n" + strings.Join(tokens, "\n") + "\n"
			add(tc)
		}
	}
	for i, got := range check.LeanRows("godiff-tar-gnu-sparse-pax", len(cases), &input) {
		if got != cases[i].Want {
			return fmt.Errorf("case %d %+v: Lean returned %q", i, cases[i], got)
		}
	}
	file, err := os.CreateTemp("", "golean-tar-gnu-sparse-pax-*.json")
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
	if err := os.Setenv("GOLEAN_TAR_SPARSE_PAX_CASES", file.Name()); err != nil {
		return err
	}
	const fixture = "difftest/archive/tar/gnu-sparse-pax/testdata/gnu_sparse_pax_test.go"
	if err := check.TestInPackage("archive/tar", "TestGoLeanGNUSparsePAX", fixture); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched GNU sparse map and PAX header handling on %d cases\n", len(cases))
	return nil
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
