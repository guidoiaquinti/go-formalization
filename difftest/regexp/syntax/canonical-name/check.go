package main

import (
	"bufio"
	"bytes"
	"fmt"
	"log"
	"math/rand"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func oracle(input string) string {
	clean := strings.NewReplacer("_", "", "-", "", " ", "").Replace(input)
	if clean == "" {
		return clean
	}
	result := []byte(clean)
	const lower = "abcdefghijklmnopqrstuvwxyz"
	const upper = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	if i := strings.IndexByte(lower, result[0]); i >= 0 {
		result[0] = upper[i]
	}
	for j := 1; j < len(result); j++ {
		if i := strings.IndexByte(upper, result[j]); i >= 0 {
			result[j] = lower[i]
		}
	}
	return string(result)
}

func render(dst *bytes.Buffer, input string) {
	dst.WriteByte('0')
	for i := range len(input) {
		fmt.Fprintf(dst, " %d", input[i])
	}
}

func main() {
	cases := []string{"", "Ab", "abc", "aBB", "-_ ", " -abc", "1AB", "\xffA"}
	for first := range 256 {
		for second := range 256 {
			cases = append(cases, string([]byte{byte(first), byte(second)}))
		}
	}
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for range 20_000 {
			const alphabet = " -_aAbBzZ01\x00\xff"
			data := make([]byte, random.Intn(33))
			for i := range data {
				data[i] = alphabet[random.Intn(len(alphabet))]
			}
			cases = append(cases, string(data))
		}
	}

	var input bytes.Buffer
	for _, raw := range cases {
		render(&input, raw)
		input.WriteByte('\n')
	}

	file, err := os.CreateTemp("", "golean-syntax-canonical-name")
	must(err)
	defer os.Remove(file.Name())
	defer file.Close()
	writer := bufio.NewWriter(file)
	var formatted bytes.Buffer
	for i, row := range check.LeanRows("godiff-regexp-syntax-canonical-name", len(cases), &input) {
		raw := cases[i]
		want := oracle(raw)
		formatted.Reset()
		render(&formatted, want)
		if row != formatted.String() {
			log.Fatalf("input %q: Lean got %q, want %q", raw, row, formatted.String())
		}
		_, err := fmt.Fprintf(writer, "x%x x%x\n", raw, want)
		must(err)
	}
	must(writer.Flush())
	must(file.Close())
	must(os.Setenv("GOLEAN_CANONICAL_NAME_ROWS", file.Name()))
	must(check.TestInPackage("regexp/syntax", "TestGoLeanCanonicalName",
		"difftest/regexp/syntax/canonical-name/testdata/canonical_name_test.go"))
	fmt.Printf("%d rows agree, including all two-byte inputs and seeds 17, 2718, 65537\n", len(cases))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
