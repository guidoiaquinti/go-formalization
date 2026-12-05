package fmt_test

import (
	"bufio"
	"encoding/hex"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestGoLeanFmtCharacter(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_FMT_CHARACTER_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	for i := 1; scanner.Scan(); i++ {
		input, output, found := strings.Cut(scanner.Text(), "|")
		if !found {
			t.Fatalf("case %d: missing Lean output", i)
		}
		var value uint64
		var width, flags int
		if _, err := fmt.Sscan(input, &value, &width, &flags); err != nil {
			t.Fatal(err)
		}
		r := '�'
		if value <= 0x10ffff && (value < 0xd800 || value > 0xdfff) {
			r = rune(value)
		}
		quote := strconv.QuoteRune(r)
		if flags&8 != 0 {
			quote = strconv.QuoteRuneToASCII(r)
		}
		plain, quoted := fmt.GoLeanFmtCharacter(value, width, flags)
		leanPlain, leanQuoted, found := strings.Cut(output, "|")
		if !found {
			t.Fatalf("case %d: missing Lean quoted output", i)
		}
		for _, comparison := range []struct {
			name, goOutput, leanOutput, text string
		}{
			{"fmtC", plain, leanPlain, string(r)},
			{"fmtQc", quoted, leanQuoted, quote},
		} {
			want := padCharacter(comparison.text, width, flags)
			if comparison.goOutput != want || comparison.leanOutput != hex.EncodeToString([]byte(want)) {
				t.Fatalf("case %d (%s), %s: Go %x, Lean %s, expected %x",
					i, input, comparison.name, comparison.goOutput, comparison.leanOutput, want)
			}
		}
		if value > 0x10ffff {
			plainReplacement, quotedReplacement := fmt.GoLeanFmtCharacter(0xfffd, width, flags)
			if plain != plainReplacement || quoted != quotedReplacement {
				t.Fatalf("case %d (%s): overflow differs from replacement character", i, input)
			}
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
}

func padCharacter(text string, width, flags int) string {
	padding := width - utf8.RuneCountInString(text)
	switch {
	case flags&1 == 0 || padding <= 0:
		return text
	case flags&2 != 0:
		return text + strings.Repeat(" ", padding)
	case flags&4 != 0:
		return strings.Repeat("0", padding) + text
	default:
		return strings.Repeat(" ", padding) + text
	}
}
