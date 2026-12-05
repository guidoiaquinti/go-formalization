package main

import (
	"fmt"
	"go/token"
	"log"
	"math/rand/v2"
	"regexp"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

var keywords = []struct {
	name string
	tok  token.Token
}{
	{"break", token.BREAK}, {"case", token.CASE}, {"chan", token.CHAN}, {"const", token.CONST},
	{"continue", token.CONTINUE}, {"default", token.DEFAULT}, {"defer", token.DEFER},
	{"else", token.ELSE}, {"fallthrough", token.FALLTHROUGH}, {"for", token.FOR},
	{"func", token.FUNC}, {"go", token.GO}, {"goto", token.GOTO}, {"if", token.IF},
	{"import", token.IMPORT}, {"interface", token.INTERFACE}, {"map", token.MAP},
	{"package", token.PACKAGE}, {"range", token.RANGE}, {"return", token.RETURN},
	{"select", token.SELECT}, {"struct", token.STRUCT}, {"switch", token.SWITCH},
	{"type", token.TYPE}, {"var", token.VAR},
}

// Match the identifier grammar independently of the token rune scan.
var identifierGrammar = regexp.MustCompile(`\A[\p{L}_][\p{L}\p{Nd}_]*\z`)

var uppercaseFirst = regexp.MustCompile(`\A\p{Lu}`)

func main() {
	oracle := make(map[string]token.Token, len(keywords))
	for _, keyword := range keywords {
		oracle[keyword.name] = keyword.tok
	}
	var input strings.Builder
	var rows []string
	var outcomes []string
	appendCase := func(word string) {
		want, inTable := oracle[word]
		if !inTable {
			want = token.IDENT
		}
		if got := token.Lookup(word); got != want {
			log.Fatalf("lookup(%q): Go returned %v, want %v", word, got, want)
		}
		if got := token.IsKeyword(word); got != inTable {
			log.Fatalf("IsKeyword(%q): Go returned %t, want %t", word, got, inTable)
		}
		identifier := !inTable && identifierGrammar.MatchString(word)
		if got := token.IsIdentifier(word); got != identifier {
			log.Fatalf("IsIdentifier(%q): Go returned %t, want %t", word, got, identifier)
		}
		exported := uppercaseFirst.MatchString(word)
		if got := token.IsExported(word); got != exported {
			log.Fatalf("IsExported(%q): Go returned %t, want %t", word, got, exported)
		}
		input.WriteByte('0')
		for i := range len(word) {
			fmt.Fprintf(&input, " %d", word[i])
		}
		input.WriteByte('\n')
		rows = append(rows, word)
		outcomes = append(outcomes, fmt.Sprintf("%d %t %t %t", want, inTable, identifier, exported))
	}
	for _, word := range []string{"", "\x00", "\xff", "é", "ＦＯＲ", "go\x00", "_", "true", "nil", "١", "x١", "ᠠ", "ξ_০", "Ⅸ", "á", "𝔘", "界9", "🙂x", "a\uFFFD", "\uFEFFx", "A\xff", "\xffA", "Δ", "δ", "ǅ", "É", "ᾈ", "A9!"} {
		appendCase(word)
	}
	for _, keyword := range keywords {
		word := keyword.name
		appendCase(word)
		appendCase(strings.ToUpper(word))
		appendCase("_" + word)
		appendCase(word + "_")
		work := []byte(word)
		for i := range work {
			appendCase(word[:i] + word[i+1:])
			for char := range 256 {
				work[i] = byte(char)
				appendCase(string(work))
			}
			work[i] = word[i]
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			work := make([]byte, random.IntN(21))
			for i := range work {
				work[i] = byte(random.Uint32())
			}
			appendCase(string(work))
		}
	}
	for i, got := range check.LeanRows("godiff-go-token-lookup", len(rows), strings.NewReader(input.String())) {
		if want := outcomes[i]; got != want {
			log.Fatalf("token-name predicates for %q: Lean returned %q, want %q", rows[i], got, want)
		}
	}
	fmt.Printf("%d cases each for Lookup, IsKeyword, IsIdentifier and IsExported agreed in Go and Lean\n", len(rows))
}
