package main

import (
	"errors"
	"fmt"
	"log"
	"math/rand/v2"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func testInputs() []string {
	inputs := []string{"", "\x00", "\n\r\t", "identical text", "é🧪", "\xff\xc0\x80", strings.Repeat("x\x00é", 1024)}
	for b := range 256 {
		inputs = append(inputs, string([]byte{byte(b)}))
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 17_000 {
			raw := make([]byte, random.IntN(129))
			for i := range raw {
				raw[i] = byte(random.Uint32())
			}
			inputs = append(inputs, string(raw))
		}
	}
	return inputs
}

func main() {
	texts := testInputs()
	var input strings.Builder
	wants := make([]string, len(texts))
	for i, text := range texts {
		first, second := errors.New(text), errors.New(text)
		if first == nil || second == nil || first == second || first.Error() != text || second.Error() != text {
			log.Fatalf("case %d input %q: expected distinct nonnil errors with exact message bytes", i, text)
		}

		fmt.Fprint(&input, "0")
		var want strings.Builder
		want.WriteString("distinct")
		for _, b := range []byte(text) {
			fmt.Fprintf(&input, " %d", b)
			fmt.Fprintf(&want, " %d", b)
		}
		fmt.Fprintln(&input)
		wants[i] = want.String()
	}
	for i, got := range check.LeanRows("godiff-errors-new", len(texts), strings.NewReader(input.String())) {
		if got != wants[i] {
			log.Fatalf("case %d input %q: Lean %q, want %q", i, texts[i], got, wants[i])
		}
	}
	fmt.Printf("errors.New: Go and Lean agree on fresh identity and exact text in %d paired calls\n", len(texts))
}
