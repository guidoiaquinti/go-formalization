package main

import (
	"fmt"
	"log"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"unicode"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

const casesEnv = "GOLEAN_DOC_COMMENT_IS_HEADING_CASES"

func compare() error {
	var input strings.Builder
	var expected []string
	add := func(line string) {
		want := false
		if rest, ok := strings.CutPrefix(line, "# "); ok {
			want = strings.ContainsFunc(rest, func(r rune) bool { return !unicode.IsSpace(r) })
		} else if rest, ok := strings.CutPrefix(line, "#\t"); ok {
			want = strings.ContainsFunc(rest, func(r rune) bool { return !unicode.IsSpace(r) })
		}
		expected = append(expected, strconv.FormatBool(want))
		if want {
			input.WriteByte('1')
		} else {
			input.WriteByte('0')
		}
		for i := range len(line) {
			fmt.Fprintf(&input, " %d", line[i])
		}
		input.WriteByte('\n')
	}

	add("")
	for first := range 256 {
		add(string([]byte{byte(first)}))
		for second := range 256 {
			add(string([]byte{byte(first), byte(second)}))
		}
	}
	// Include every White_Space class, plus neighboring nonspaces and
	// malformed UTF-8 bytes that must count as heading content.
	for _, suffix := range []string{
		"\t\n\v\f\r ", "\u0085", "\u00a0", "\u1680",
		"\u2000\u2001\u2002\u2003\u2004\u2005\u2006\u2007\u2008\u2009\u200a",
		"\u2028\u2029", "\u202f", "\u205f", "\u3000",
		"\x00", "\xff", "\xc2", "\u200b", "\ufeff", "#",
	} {
		add("# " + suffix)
		add("#\t" + suffix + " title ")
		add("#" + suffix + "title")
	}
	seeds := []uint64{17, 103, 2027}
	for _, seed := range seeds {
		random := rand.New(rand.NewPCG(seed, 0))
		for i := range 20000 {
			var line strings.Builder
			if i%2 == 0 {
				line.WriteString("# ")
			} else {
				line.WriteString("#\t")
			}
			for range random.IntN(24) {
				if i%4 < 2 {
					spaces := []rune{' ', '\t', '\n', '\u0085', '\u00a0', '\u2003', '\u3000'}
					line.WriteRune(spaces[random.IntN(len(spaces))])
				} else {
					line.WriteByte(byte(random.Uint32()))
				}
			}
			add(line.String())
		}
	}

	dir, err := os.MkdirTemp("", "golean-doc-comment-is-heading-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "cases")
	if err := os.WriteFile(path, []byte(input.String()), 0600); err != nil {
		return err
	}
	if err := os.Setenv(casesEnv, path); err != nil {
		return err
	}
	defer os.Unsetenv(casesEnv)
	const fixture = "difftest/go/doc/comment/is-heading/testdata/is_heading_test.go"
	if err := check.TestInPackage("go/doc/comment", "TestGoLeanIsHeading", fixture); err != nil {
		return err
	}
	const executable = "godiff-doc-comment-is-heading"
	for i, got := range check.LeanRows(executable, len(expected), strings.NewReader(input.String())) {
		if got != expected[i] {
			return fmt.Errorf("case %d: Lean returned %q, want %s", i, got, expected[i])
		}
	}
	fmt.Printf("go/doc/comment.isHeading: %d Go and Lean cases agree (PCG seeds %v, stream 0)\n",
		len(expected), seeds)
	return nil
}

func main() {
	if err := compare(); err != nil {
		log.Fatal(err)
	}
}
