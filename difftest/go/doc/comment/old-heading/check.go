package main

import (
	"fmt"
	"log"
	"math"
	"math/rand"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"unicode"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type testCase struct {
	line string
	all  []string
	off  int
}

func (c testCase) recognize(trimmed string) string {
	if c.off <= 0 {
		return "false"
	}
	if c.off > len(c.all) {
		return "panic"
	}
	if c.off >= len(c.all)-2 {
		return "false"
	}
	if c.all[c.off-1] != "" || c.all[c.off+1] != "" ||
		strings.HasPrefix(c.all[c.off+2], " ") || strings.HasPrefix(c.all[c.off+2], "\t") {
		return "false"
	}
	runes := []rune(trimmed)
	if len(runes) == 0 || !unicode.Is(unicode.Lu, runes[0]) ||
		!unicode.In(runes[len(runes)-1], unicode.L, unicode.Nd) {
		return "false"
	}
	const forbidden = ";:!?+*/=[]{}_^°&§~%#@<\">\\"
	for i, r := range runes {
		tail := runes[i+1:]
		switch {
		case strings.ContainsRune(forbidden, r):
			return "false"
		case r == '\'' && (len(tail) == 0 || tail[0] != 's' || len(tail) > 1 && tail[1] != ' '):
			return "false"
		case r == '.' && (len(tail) == 0 || tail[0] == ' '):
			return "false"
		}
	}
	return "true"
}

func leanBytes(data string) string {
	var out strings.Builder
	out.WriteByte('x')
	for i := range len(data) {
		out.WriteByte(',')
		out.WriteString(strconv.Itoa(int(data[i])))
	}
	return out.String()
}

func cases() ([]testCase, int) {
	contexts := []struct {
		lines []string
		off   int
	}{
		{[]string{"", "mismatch", "", "Body"}, 1},
		{[]string{"", "mismatch", "", "\u00a0Body"}, 1},
		{[]string{"", "mismatch", "", ""}, 1},
		{[]string{"previous", "mismatch", "", "Body"}, 1},
		{[]string{"", "mismatch", "\t", "Body"}, 1},
		{[]string{"", "mismatch", "", "\tBody"}, 1},
		{[]string{"", "mismatch", "", " Body"}, 1},
		{[]string{"", "mismatch", ""}, 1},
		{[]string{""}, 1},
		{[]string{""}, 2},
		{nil, 0},
		{nil, -1},
		{nil, math.MinInt},
		{nil, math.MaxInt},
		{[]string{"one", "", "mismatch", "", "Body"}, 2},
	}
	texts := []string{"", "Heading", "A", "α", "Ä", "ǅend", "𐐀Name", "A٣", "Δelta²", "A en français",
		"\u0085\u3000Heading\u00a0", "Heading (ABC), Name", "Heading.", "Go.Doc", "Go. Doc",
		"Go.\tDoc", "Go.\u00a0Doc", "Alice's", "Alice's Book's Cover", "Alice's\tBook", "Alice''s",
		"Heading http://example.invalid", "Heading [A]", "Heading\x00A",
		"Heading\xffA", "Heading\xff", "\xffHeading"}
	for _, r := range ";:!?+*/=[]{}_^°&§~%#@<\">\\" {
		texts = append(texts, "A"+string(r)+"B")
	}
	var out []testCase
	for _, context := range contexts {
		for _, text := range texts {
			out = append(out, testCase{text, context.lines, context.off})
		}
	}
	boundaries := len(out)
	seeds := []int64{17, 2718, 65537}
	for sample, seed := range seeds {
		rng := rand.New(rand.NewSource(seed))
		pick := func(values []string) string { return values[rng.Intn(len(values))] }
		randomBytes := func(max int) string {
			data := make([]byte, rng.Intn(max+1))
			rng.Read(data)
			return string(data)
		}
		for range 50000*(sample+1)/len(seeds) - 50000*sample/len(seeds) {
			line := randomBytes(32)
			if rng.Intn(4) != 0 {
				line = pick([]string{"", " ", "\t", "\u2007"}) +
					pick([]string{"A", "Δ", "あ", "a", "𐐀", "\xff", "", "ǅ"}) +
					pick([]string{"", "A.B", "A. B", "ABC's B", "A's", "X's\tB", "(_)", "§", randomBytes(12)}) +
					pick([]string{"", "A", "a", "٣", "²", ".", "»", "\xff"}) +
					pick([]string{"", " ", "\u0085", "\u2000"})
			}
			context := contexts[rng.Intn(len(contexts))]
			if rng.Intn(3) == 0 {
				length := rng.Intn(9)
				neighbors := make([]string, length)
				for i := range neighbors {
					neighbors[i] = pick([]string{"", "", "\t", " Body", "\u00a0Body", randomBytes(8)})
				}
				context.lines, context.off = neighbors, rng.Intn(length+5)-2
			}
			out = append(out, testCase{line, context.lines, context.off})
		}
	}
	return out, boundaries
}

func compare() error {
	allCases, boundaries := cases()
	var native, lean strings.Builder
	wants := make([]string, len(allCases))
	for i, c := range allCases {
		trimmed := strings.TrimFunc(c.line, unicode.IsSpace)
		want := c.recognize(trimmed)
		fmt.Fprintf(&native, "%d x%x x%x %s", c.off, c.line, trimmed, want)
		fmt.Fprintf(&lean, "%d %d %s", strconv.IntSize, c.off, leanBytes(c.line))
		for _, line := range c.all {
			fmt.Fprintf(&native, " x%x", line)
			fmt.Fprint(&lean, " ", leanBytes(line))
		}
		fmt.Fprintln(&native)
		fmt.Fprintln(&lean)
		wants[i] = want + " " + leanBytes(trimmed) + " " + leanBytes(trimmed)
	}
	temp, err := os.MkdirTemp("", "golean-doc-old-heading-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(temp)
	path := filepath.Join(temp, "cases")
	if err := os.WriteFile(path, []byte(native.String()), 0600); err != nil {
		return err
	}
	const casesEnv = "GOLEAN_DOC_OLD_HEADING_CASES"
	if err := os.Setenv(casesEnv, path); err != nil {
		return err
	}
	defer os.Unsetenv(casesEnv)
	if err := check.TestInPackage("go/doc/comment", "TestGoLeanOldHeading",
		"difftest/go/doc/comment/old-heading/testdata/old_heading_test.go"); err != nil {
		return err
	}
	for i, got := range check.LeanRows("godiff-doc-comment-old-heading", len(allCases), strings.NewReader(lean.String())) {
		if got != wants[i] {
			return fmt.Errorf("case %d %+v: Lean got %q, want %q", i, allCases[i], got, wants[i])
		}
	}
	fmt.Printf("go/doc/comment isOldHeading and parseDoc.oldHeading agreed on %d boundaries and %d samples (seeds [17 2718 65537])\n",
		boundaries, len(allCases)-boundaries)
	return nil
}

func main() {
	if err := compare(); err != nil {
		log.Fatal(err)
	}
}
