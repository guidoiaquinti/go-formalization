package main

import (
	"bytes"
	"encoding/hex"
	"fmt"
	"log"
	"math"
	"math/rand/v2"
	"strconv"
	"text/scanner"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

var tokenNames = map[rune]string{
	scanner.EOF: "EOF", scanner.Ident: "Ident", scanner.Int: "Int",
	scanner.Float: "Float", scanner.Char: "Char", scanner.String: "String",
	scanner.RawString: "RawString", scanner.Comment: "Comment",
}

func main() {
	var input bytes.Buffer
	var tokens []rune
	add := func(token rune) {
		fmt.Fprintln(&input, token)
		tokens = append(tokens, token)
	}
	for token := rune(-16); token <= 255; token++ {
		add(token)
	}
	for _, token := range []rune{math.MinInt32, math.MaxInt32, 0x7ff, 0x800,
		0xd7ff, 0xd800, 0xdfff, 0xe000, 0x2028, 0x2029, 0xfffd, 0xffff,
		0x10000, 0x10ffff, 0x110000} {
		add(token)
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			switch random.IntN(3) {
			case 0:
				add(rune(random.IntN(0x110000)))
			case 1:
				add(rune(random.Uint32()))
			case 2:
				add(rune(random.IntN(1024) - 16))
			}
		}
	}
	for i, lean := range check.LeanRows("godiff-scanner-token-string", len(tokens), &input) {
		token := tokens[i]
		want, known := tokenNames[token]
		if !known {
			want = strconv.Quote(string(token))
		}
		if got := scanner.TokenString(token); got != want || lean != hex.EncodeToString([]byte(want)) {
			log.Fatalf("case %d (token %d): Go %q, Lean hex %s, expected %q", i, token, got, lean, want)
		}
	}
	fmt.Printf("Go and Lean matched scanner.TokenString on %d inputs\n", len(tokens))
}
