package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func reference(text string) (int, bool) {
	for index, r := range text {
		if r == '_' || unicode.IsLetter(r) || (index != 0 && '0' <= r && r <= '9') {
			continue
		}
		return index, false
	}
	initial, _ := utf8.DecodeRuneInString(text)
	return len(text), unicode.IsUpper(initial)
}

type fixture struct {
	Bytes []byte
	Size  int
	Name  bool
}

func compare() error {
	var cases []fixture
	var input strings.Builder
	add := func(text string) {
		size, name := reference(text)
		cases = append(cases, fixture{[]byte(text), size, name})
		input.WriteByte('0')
		for i := range len(text) {
			fmt.Fprintf(&input, " %d", text[i])
		}
		input.WriteByte('\n')
	}

	add("")
	for a := range 256 {
		add(string([]byte{byte(a)}))
		for b := range 256 {
			add(string([]byte{byte(a), byte(b)}))
		}
	}
	parts := []string{"", "_", "A", "z", "0", "9", "Γ", "γ", "ǅ", "Ⅳ", "𐐀", "𐐨", "中",
		"²", "٣", "𐒠", "́", "\u200d", "�", "\x00", "\xff", "\xf0\x80", "-"}
	for _, a := range parts {
		for _, b := range parts {
			add(a + b)
			add("A" + a + b)
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 17_000 {
			var text strings.Builder
			for range random.IntN(10) {
				switch random.IntN(3) {
				case 0:
					text.WriteString(parts[random.IntN(len(parts))])
				case 1:
					text.WriteByte(byte(random.Uint32()))
				default:
					text.WriteRune(rune(random.IntN(utf8.MaxRune + 1)))
				}
			}
			add(text.String())
		}
	}

	dir, err := os.MkdirTemp("", "golean-doc-identifier-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "cases")
	data, err := json.Marshal(cases)
	if err != nil {
		return err
	}
	if err := os.WriteFile(path, data, 0600); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_DOC_IDENTIFIER_CASES", path); err != nil {
		return err
	}
	defer os.Unsetenv("GOLEAN_DOC_IDENTIFIER_CASES")
	const fixture = "difftest/go/doc/comment/identifier/testdata/identifier_test.go"
	if err := check.TestInPackage("go/doc/comment", "TestGoLeanIdentifier", fixture); err != nil {
		return err
	}
	for i, got := range check.LeanRows("godiff-doc-comment-identifier", len(cases), strings.NewReader(input.String())) {
		c := cases[i]
		var row strings.Builder
		var ok, isName int
		if c.Size != 0 {
			ok = 1
		}
		if c.Name {
			isName = 1
		}
		fmt.Fprintf(&row, "%d %d", ok, isName)
		for _, b := range c.Bytes[:c.Size] {
			fmt.Fprintf(&row, " %d", b)
		}
		if got != row.String() {
			return fmt.Errorf("case %d, input %q: Lean = %q, want %q", i, c.Bytes, got, row.String())
		}
	}
	fmt.Printf("go/doc/comment.ident and isName: %d raw-byte profiles agreed per declaration\n", len(cases))
	return nil
}

func main() {
	if err := compare(); err != nil {
		log.Fatal(err)
	}
}
