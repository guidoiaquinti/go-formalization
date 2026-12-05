package regexp

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"regexp/syntax"
	"strings"
	"testing"
)

func testMatchError(err error) int {
	if err == nil {
		return 0
	}
	switch err.(*syntax.Error).Code {
	case syntax.ErrMissingParen:
		return 1
	case syntax.ErrMissingBracket:
		return 2
	case syntax.ErrMissingRepeatArgument:
		return 3
	case syntax.ErrInvalidRepeatOp:
		return 4
	}
	return -1
}

func testMatchBit(b bool) int {
	if b {
		return 1
	}
	return 0
}

func TestGoLeanRegexpMatchWrappers(t *testing.T) {
	dir := os.Getenv("GOLEAN_REGEXP_MATCH_DIR")
	input, err := os.ReadFile(filepath.Join(dir, "input"))
	if err != nil {
		t.Fatal(err)
	}
	expectedErrors := map[string]int{"(": 1, "[": 2, "*": 3, "a**": 4}
	var output, programs strings.Builder
	for i, row := range strings.Split(strings.TrimSpace(string(input)), "\n") {
		var pattern, text string
		var longest int
		_, err := fmt.Sscanf(row, "%q %q %d", &pattern, &text, &longest)
		if err != nil {
			t.Fatalf("row %d: %v", i, err)
		}
		data := []byte(text)
		a, ae := Match(pattern, data)
		b, be := MatchString(pattern, text)
		c, ce := MatchReader(pattern, bytes.NewReader(data))
		re, compileErr := Compile(pattern)
		for _, err := range []error{ae, be, ce} {
			if (err == nil) != (compileErr == nil) || err != nil && err.Error() != compileErr.Error() {
				t.Fatalf("row %d: %q returned %v, Compile returned %v", i, pattern, err, compileErr)
			}
		}
		fmt.Fprintf(&output, "%d:%d %d:%d %d:%d", testMatchBit(a), testMatchError(ae), testMatchBit(b), testMatchError(be), testMatchBit(c), testMatchError(ce))
		failure := expectedErrors[pattern]
		if failure != testMatchError(compileErr) {
			t.Fatalf("row %d: unexpected Compile result for %q: %v", i, pattern, compileErr)
		}
		if failure != 0 {
			fmt.Fprintln(&output, " - - -")
			fmt.Fprintf(&programs, "%d 0 0 0 0 0\n", failure)
			continue
		}
		if longest == 1 {
			re.Longest()
		}
		x, y, z := re.Match(data), re.MatchString(text), re.MatchReader(strings.NewReader(text))
		if pattern == "a" || pattern == "" {
			want := strings.Contains(text, pattern)
			if a != want || b != want || c != want || x != want || y != want || z != want {
				t.Fatalf("row %d: literal match disagrees with substring search", i)
			}
		}
		fmt.Fprintf(&output, " %d %d %d\n", testMatchBit(x), testMatchBit(y), testMatchBit(z))
		fmt.Fprintf(&programs, "0 %d %d %d %d %d", re.prog.Start, re.cond, re.minInputLen, longest, len(data))
		for _, b := range data {
			fmt.Fprintf(&programs, " %d", b)
		}
		for _, inst := range re.prog.Inst {
			fmt.Fprintf(&programs, " %d %d %d %d", inst.Op, inst.Out, inst.Arg, len(inst.Rune))
			for _, r := range inst.Rune {
				fmt.Fprintf(&programs, " %d", r)
			}
		}
		fmt.Fprintln(&programs)
	}
	if err := os.WriteFile(filepath.Join(dir, "programs"), []byte(programs.String()), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "output"), []byte(output.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
