package regexp

import (
	"fmt"
	"iter"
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

func iteratorValues[T any](t *testing.T, seq iter.Seq[T], receive int) []T {
	values := make([]T, 0)
	seq(func(value T) bool {
		if len(values) >= receive {
			t.Fatal("iterator yielded after callback declined another value")
		}
		values = append(values, value)
		return len(values) < receive
	})
	return values
}

func TestGoLeanRegexpUnlimitedIterators(t *testing.T) {
	dir := os.Getenv("GOLEAN_REGEXP_UNLIMITED_ITERATORS_DIR")
	input, err := os.ReadFile(filepath.Join(dir, "input"))
	if err != nil {
		t.Fatal(err)
	}
	var output, programs strings.Builder
	for i, row := range strings.Split(strings.TrimSpace(string(input)), "\n") {
		var pattern, text string
		var longest, receive int
		_, err := fmt.Sscanf(row, "%q %q %d %d", &pattern, &text, &longest, &receive)
		if err != nil {
			t.Fatalf("row %d: %v", i, err)
		}
		re := MustCompile(pattern)
		if longest == 1 {
			re.Longest()
		}
		data := []byte(text)
		a := iteratorValues(t, re._All(data), receive)
		ai := iteratorValues(t, re._AllIndex(data), receive)
		b := iteratorValues(t, re._AllString(text), receive)
		bi := iteratorValues(t, re._AllStringIndex(text), receive)
		c := iteratorValues(t, re._AllSubmatch(data), receive)
		ci := iteratorValues(t, re._AllSubmatchIndex(data), receive)
		d := iteratorValues(t, re._AllStringSubmatch(text), receive)
		di := iteratorValues(t, re._AllStringSubmatchIndex(text), receive)
		if pattern == "a" {
			var want [][]int
			for i := 0; i < len(text) && len(want) < receive; i++ {
				if text[i] == 'a' {
					want = append(want, []int{i, i + 1})
				}
			}
			for _, got := range [][][]int{ai, bi, ci, di} {
				if !slices.EqualFunc(got, want, slices.Equal[[]int]) {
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
			re.minInputLen, longest, re.prog.NumCap, re.numSubexp, receive, len(data))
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
