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

func TestGoLeanRegexpReplaceSplit(t *testing.T) {
	dir := os.Getenv("GOLEAN_REGEXP_REPLACE_SPLIT_DIR")
	input, err := os.ReadFile(filepath.Join(dir, "input"))
	if err != nil {
		t.Fatal(err)
	}
	var output, programs strings.Builder
	for i, row := range strings.Split(strings.TrimSpace(string(input)), "\n") {
		var pattern, text, template string
		var longest, limit int
		_, err := fmt.Sscanf(row, "%q %q %q %d %d", &pattern, &text, &template, &longest, &limit)
		if err != nil {
			t.Fatalf("row %d: %v", i, err)
		}
		re := MustCompile(pattern)
		if longest == 1 {
			re.Longest()
		}
		data := []byte(text)
		a, as := re.ReplaceAll(data, []byte(template)), re.ReplaceAllString(text, template)
		b, bs := re.ReplaceAllLiteral(data, []byte(template)), re.ReplaceAllLiteralString(text, template)
		repl := func(s string) string { return "#" + s + "$" }
		c := re.ReplaceAllFunc(data, func(b []byte) []byte { return []byte(repl(string(b))) })
		cs := re.ReplaceAllStringFunc(text, repl)
		direct := re.replaceAll(data, "", 2*(re.numSubexp+1), func(dst []byte, ids []int) []byte {
			dst = append(dst, '!', byte(len(ids)))
			return append(dst, repl(text[ids[0]:ids[1]])...)
		})
		parts := re.Split(text, limit)
		if pattern == "a" {
			if bs != strings.ReplaceAll(text, "a", template) || !slices.Equal(parts, strings.SplitN(text, "a", limit)) {
				t.Fatalf("row %d: disagreement with literal string substitution or split", i)
			}
		}
		renderString := func(s string) string { return findBytes([]byte(s)) }
		fmt.Fprintf(&output, "%s %s %s %s %s %s %s %s\n", findBytes(a), renderString(as),
			findBytes(b), renderString(bs), findBytes(c), renderString(cs), findBytes(direct), findList(parts, renderString))
		empty := 0
		if pattern == "" {
			empty = 1
		}
		fmt.Fprintf(&programs, "%d %d %d %d %d %d %d %d %d %d", re.prog.Start, re.cond,
			re.minInputLen, longest, re.prog.NumCap, re.numSubexp, limit, empty, len(data), len(template))
		for _, field := range []string{text, template} {
			for _, b := range []byte(field) {
				fmt.Fprintf(&programs, " %d", b)
			}
		}
		names := re.SubexpNames()
		for i := 0; i <= re.numSubexp; i++ {
			name := names[i]
			fmt.Fprintf(&programs, " %d", len(name))
			for _, b := range []byte(name) {
				fmt.Fprintf(&programs, " %d", b)
			}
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
