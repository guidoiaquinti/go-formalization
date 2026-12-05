package gob

import (
	"bufio"
	"fmt"
	"math/rand/v2"
	"os"
	"testing"
	"unicode"
	"unicode/utf8"
)

func TestGoLeanGobIsExported(t *testing.T) {
	file, err := os.Create(os.Getenv("GOLEAN_GOB_IS_EXPORTED_ROWS"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	rows := bufio.NewWriter(file)
	checkName := func(name string) {
		t.Helper()
		lead, _ := utf8.DecodeRuneInString(name)
		want := unicode.Is(unicode.Lu, lead)
		got := isExported(name)
		if got != want {
			t.Fatalf("isExported(%q) = %t, want %t", name, got, want)
		}
		if _, err := fmt.Fprint(rows, "0"); err != nil {
			t.Fatal(err)
		}
		for i := range len(name) {
			if _, err := fmt.Fprint(rows, " ", name[i]); err != nil {
				t.Fatal(err)
			}
		}
		if _, err := fmt.Fprintf(rows, "|%t\n", got); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"", "\x00A", "A\xff", "aA", "\xc0\x80A", "\xed\xa0\x80A", "\xf4\x90\x80\x80", "\xef\xbf\xbdA", "ǅA", "𐐀x"} {
		checkName(name)
	}
	for b := range 256 {
		checkName(string([]byte{byte(b)}))
		checkName(string([]byte{byte(b), 'A'}))
	}
	// Include every uppercase scalar and its neighbors. This also covers
	// alternating upper/lower runs that share one Go table range.
	checkUpper := func(value rune) {
		checkName(string(value - 1))
		checkName(string(value))
		checkName(string(value + 1))
	}
	for _, r := range unicode.Lu.R16 {
		for value := rune(r.Lo); value <= rune(r.Hi); value += rune(r.Stride) {
			checkUpper(value)
		}
	}
	for _, r := range unicode.Lu.R32 {
		for value := rune(r.Lo); value <= rune(r.Hi); value += rune(r.Stride) {
			checkUpper(value)
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for i := range 17000 {
			suffix := []byte{byte(random.Uint64()), byte(random.Uint64()), byte(random.Uint64())}
			if i%2 == 0 {
				checkName(string(rune(random.IntN(utf8.MaxRune+1))) + string(suffix))
			} else {
				checkName(string(suffix))
			}
		}
	}
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
