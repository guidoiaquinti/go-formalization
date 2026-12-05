package regexp

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func findList[T any](items []T, render func(T) string) string {
	if items == nil {
		return "nil"
	}
	parts := make([]string, len(items))
	for i, item := range items {
		parts[i] = render(item)
	}
	return "[" + strings.Join(parts, ",") + "]"
}

func findBytes(s []byte) string {
	return findList(s, func(b byte) string { return strconv.Itoa(int(b)) })
}

func TestGoLeanRegexpFindWrappers(t *testing.T) {
	dir := os.Getenv("GOLEAN_REGEXP_FIND_DIR")
	input, err := os.ReadFile(filepath.Join(dir, "input"))
	if err != nil {
		t.Fatal(err)
	}
	var output, programs strings.Builder
	for i, row := range strings.Split(strings.TrimSpace(string(input)), "\n") {
		var pattern, text string
		var longest int
		_, err := fmt.Sscanf(row, "%q %q %d", &pattern, &text, &longest)
		if err != nil {
			t.Fatalf("row %d: %v", i, err)
		}
		re := MustCompile(pattern)
		if longest == 1 {
			re.Longest()
		}
		data := []byte(text)
		a, ai := re.Find(data), re.FindIndex(data)
		b, bi := re.FindString(text), re.FindStringIndex(text)
		c, ci := re.FindSubmatch(data), re.FindSubmatchIndex(data)
		d, di := re.FindStringSubmatch(text), re.FindStringSubmatchIndex(text)
		if pattern == "a" || pattern == "" {
			var want []int
			if pos := strings.Index(text, pattern); pos >= 0 {
				want = []int{pos, pos + len(pattern)}
			}
			for _, got := range [][]int{ai, bi, ci, di} {
				if !slices.Equal(got, want) || (got == nil) != (want == nil) {
					t.Fatalf("row %d: literal index %v, want %v", i, got, want)
				}
			}
		}
		fmt.Fprintf(&output, "%s %s %s %s %s %s %s %s\n", findBytes(a), findList(ai, strconv.Itoa),
			findBytes([]byte(b)), findList(bi, strconv.Itoa), findList(c, findBytes), findList(ci, strconv.Itoa),
			findList(d, func(s string) string { return findBytes([]byte(s)) }), findList(di, strconv.Itoa))
		fmt.Fprintf(&programs, "%d %d %d %d %d %d %d", re.prog.Start, re.cond, re.minInputLen, longest, re.prog.NumCap, re.numSubexp, len(data))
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
