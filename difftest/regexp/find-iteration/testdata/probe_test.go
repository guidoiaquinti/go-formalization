package regexp

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp/syntax"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func iterationList[T any](items []T, render func(T) string) string {
	if items == nil {
		return "nil"
	}
	parts := make([]string, len(items))
	for i, item := range items {
		parts[i] = render(item)
	}
	return "[" + strings.Join(parts, ",") + "]"
}

func iterationInts(xs []int) string {
	return iterationList(xs, strconv.Itoa)
}

func TestGoLeanRegexpFindIteration(t *testing.T) {
	impossible := MustCompile("a")
	impossible.cond = ^syntax.EmptyOp(0)
	if impossible.FindReaderIndex(strings.NewReader("a")) != nil || impossible.FindReaderSubmatchIndex(strings.NewReader("a")) != nil {
		t.Fatal("impossible conditions produced a reader match")
	}
	dir := os.Getenv("GOLEAN_REGEXP_FIND_ITERATION_DIR")
	input, err := os.ReadFile(filepath.Join(dir, "input"))
	if err != nil {
		t.Fatal(err)
	}
	var output, programs strings.Builder
	for i, row := range strings.Split(strings.TrimSpace(string(input)), "\n") {
		var pattern, text string
		var longest, pos, caps, mode, dst, max, receive int
		_, err := fmt.Sscanf(row, "%q %q %d %d %d %d %d %d %d", &pattern, &text, &longest, &pos, &caps, &mode, &dst, &max, &receive)
		if err != nil {
			t.Fatalf("row %d: %v", i, err)
		}
		re := MustCompile(pattern)
		if longest == 1 {
			re.Longest()
		}
		count := []int{0, 2, re.prog.NumCap}[caps]
		var prefix []int
		if dst == 1 {
			prefix = []int{99}
		}
		var rd io.RuneReader
		var data []byte
		in := text
		switch mode {
		case 1:
			data, in = []byte(text), ""
		case 2:
			rd, in = strings.NewReader(text), ""
			// A streaming reader starts at its first rune.
			pos = 0
		}
		a := re.FindReaderIndex(strings.NewReader(text))
		b := re.FindReaderSubmatchIndex(strings.NewReader(text))
		if !slices.Equal(a, re.FindStringIndex(text)) || !slices.Equal(b, re.FindStringSubmatchIndex(text)) {
			t.Fatalf("row %d: reader and string indexes disagree", i)
		}
		c := re.find(rd, data, in, pos, count, prefix)
		iterations := make([][]int, 0)
		if mode == 2 {
			in = text
		}
		for ids := range re.matches(in, data, max, re.prog.NumCap) {
			iterations = append(iterations, slices.Clone(ids))
			if len(iterations) == receive {
				break
			}
		}
		if max == 0 && len(iterations) != 0 {
			t.Fatalf("row %d: zero limit yielded matches", i)
		}
		fmt.Fprintf(&output, "%s %s %s %s\n", iterationInts(a), iterationInts(b), iterationInts(c), iterationList(iterations, iterationInts))
		fmt.Fprintf(&programs, "%d %d %d %d %d %d %d %d %d %d %d %d %d", re.prog.Start, re.cond,
			re.minInputLen, longest, re.prog.NumCap, re.numSubexp, pos, count, mode, dst, max, receive, len(text))
		for _, b := range []byte(text) {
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
