package main

import (
	"fmt"
	"log"
	"math/rand"
	"path"
	"path/filepath"
	"strconv"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type input struct{ pattern, name string }

func main() {
	edges := []input{
		{"", ""}, {"", "x"}, {"*", "a/b"}, {"*", "a\\b"}, {"*/b", "a/b"},
		{"**?", "é"}, {"?", "/"}, {"\\*", "*"}, {"a*[", "zzz"}, {"*[", "zzz"},
		{"a[", "zzz"}, {"[", ""}, {"[^x]", "/"}, {"[z-a]", "z"}, {"[�]", "\xff"},
		{"a*b", "abbb"}, {"*a*b", "xaab"}, {"*a/b", "foo/a/b"}, {"ab", "a"},
		{"a*\\", "b"}, {"a*[^]*b", "c"}, {"a\\*[", "b"}, {"a*[\\]]", "b"},
	}
	for b := range 256 {
		raw := string([]byte{byte(b)})
		edges = append(edges, input{raw, raw}, input{"*" + raw + "?", "q" + raw + "\xff"})
	}
	check.CompareSamples("godiff-path-match", edges, sample, encode, actual, reference)
}

func actual(c input) string {
	match, err := path.Match(c.pattern, c.name)
	if err != nil && err != path.ErrBadPattern {
		log.Fatalf("unexpected path.Match error: %v", err)
	}
	return fmt.Sprintf("%t:%t", match, err != nil)
}

func reference(c input) string {
	match, err := filepath.Match(c.pattern, c.name)
	if filepath.Separator != '/' {
		log.Fatal("reference requires slash-only filepath.Match")
	}
	if match || err != nil {
		return fmt.Sprintf("%t:%t", match, err != nil)
	}
	// The filepath matcher can stop after a mismatch. Validate each chunk
	// independently so malformed suffixes remain visible.
	inClass := false
	start := 0
	for i := 0; i < len(c.pattern); i++ {
		switch c.pattern[i] {
		case '\\':
			if i+1 < len(c.pattern) {
				i++
			}
		case '[':
			inClass = true
		case ']':
			inClass = false
		case '*':
			if !inClass {
				if _, err := filepath.Match(c.pattern[start:i], ""); err != nil {
					return "false:true"
				}
				start = i + 1
			}
		}
	}
	_, err = filepath.Match(c.pattern[start:], "")
	return fmt.Sprintf("false:%t", err != nil)
}

func encode(c input) string {
	row := strconv.AppendInt(nil, int64(len(c.pattern)), 10)
	for _, part := range []string{c.pattern, c.name} {
		for j := range len(part) {
			row = strconv.AppendUint(append(row, ' '), uint64(part[j]), 10)
		}
	}
	return string(row)
}

func sample(random *rand.Rand, i int) input {
	atoms := []string{"a", "b", "é", "🔧", "/", ".", "*", "?", "[a-z]", "[^b]", "\\*", "\\[", "[", "\\", "\xff"}
	pattern := ""
	for range random.Intn(10) {
		pattern += atoms[random.Intn(len(atoms))]
	}
	switch i % 4 {
	case 0:
		raw := make([]byte, random.Intn(32))
		random.Read(raw)
		return input{string(raw), string(raw)}
	case 1:
		return input{pattern, pattern}
	case 2:
		return input{pattern, "aaé/🔧b\xff"}
	default:
		name := make([]byte, random.Intn(24))
		random.Read(name)
		return input{pattern, string(name)}
	}
}
