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

func TestGoLeanRegexpFindAllWrappers(t *testing.T) {
	dir := os.Getenv("GOLEAN_REGEXP_FIND_ALL_DIR")
	input, err := os.ReadFile(filepath.Join(dir, "input"))
	if err != nil {
		t.Fatal(err)
	}
	var output, programs strings.Builder
	for i, row := range strings.Split(strings.TrimSpace(string(input)), "\n") {
		var pattern, text string
		var longest, limit int
		_, err := fmt.Sscanf(row, "%q %q %d %d", &pattern, &text, &longest, &limit)
		if err != nil {
			t.Fatalf("row %d: %v", i, err)
		}
		re := MustCompile(pattern)
		if longest == 1 {
			re.Longest()
		}
		data := []byte(text)
		a, ai := re.FindAll(data, limit), re.FindAllIndex(data, limit)
		b, bi := re.FindAllString(text, limit), re.FindAllStringIndex(text, limit)
		c, ci := re.FindAllSubmatch(data, limit), re.FindAllSubmatchIndex(data, limit)
		d, di := re.FindAllStringSubmatch(text, limit), re.FindAllStringSubmatchIndex(text, limit)
		if pattern == "a" {
			var want [][]int
			for i := 0; i < len(text) && (limit < 0 || len(want) < limit); i++ {
				if text[i] == 'a' {
					want = append(want, []int{i, i + 1})
				}
			}
			for _, got := range [][][]int{ai, bi, ci, di} {
				if !slices.EqualFunc(got, want, slices.Equal[[]int]) || (got == nil) != (want == nil) {
					t.Fatalf("row %d: literal indexes %v, want %v", i, got, want)
				}
			}
		}
		renderInts := func(ids []int) string { return findList(ids, strconv.Itoa) }
		renderString := func(s string) string { return findBytes([]byte(s)) }
		fmt.Fprintf(&output, "%s %s %s %s %s %s %s %s\n",
			findList(a, findBytes), findList(ai, renderInts), findList(b, renderString), findList(bi, renderInts),
			findList(c, func(xs [][]byte) string { return findList(xs, findBytes) }), findList(ci, renderInts),
			findList(d, func(xs []string) string { return findList(xs, renderString) }), findList(di, renderInts))
		fmt.Fprintf(&programs, "%d %d %d %d %d %d %d %d", re.prog.Start, re.cond,
			re.minInputLen, longest, re.prog.NumCap, re.numSubexp, limit, len(data))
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
