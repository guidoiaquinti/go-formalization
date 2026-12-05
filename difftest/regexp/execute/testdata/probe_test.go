package regexp

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp/syntax"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func executeInst(dst *strings.Builder, inst syntax.Inst, next []uint32) {
	nextLen := len(next)
	if next == nil {
		nextLen = -1
	}
	fmt.Fprintf(dst, " %d %d %d %d %d", inst.Op, inst.Out, inst.Arg, len(inst.Rune), nextLen)
	for _, r := range inst.Rune {
		fmt.Fprintf(dst, " %d", r)
	}
	for _, n := range next {
		fmt.Fprintf(dst, " %d", n)
	}
}

func executeInts(xs []int) string {
	if xs == nil {
		return "nil"
	}
	parts := make([]string, len(xs))
	for i, x := range xs {
		parts[i] = strconv.Itoa(x)
	}
	return "[" + strings.Join(parts, ",") + "]"
}

func executeFlag(b bool) int {
	if b {
		return 1
	}
	return 0
}

func TestGoLeanRegexpExecute(t *testing.T) {
	impossible := &Regexp{cond: ^syntax.EmptyOp(0)}
	if impossible.doOnePass(nil, nil, "", 0, 0, nil) != nil {
		t.Fatal("impossible one-pass conditions matched")
	}
	short := &Regexp{minInputLen: 1}
	if short.doMatch(nil, nil, "") {
		t.Fatal("input shorter than the minimum matched")
	}
	dir := os.Getenv("GOLEAN_REGEXP_EXECUTE_DIR")
	input, err := os.ReadFile(filepath.Join(dir, "input"))
	if err != nil {
		t.Fatal(err)
	}
	var output, programs strings.Builder
	for i, row := range strings.Split(strings.TrimSpace(string(input)), "\n") {
		var one, oneText, pattern, text string
		var longest, pos, caps, mode, bytes int
		_, err := fmt.Sscanf(row, "%q %q %q %q %d %d %d %d %d", &one, &oneText, &pattern, &text, &longest, &pos, &caps, &mode, &bytes)
		if err != nil {
			t.Fatalf("row %d: %v", i, err)
		}
		re := MustCompile(pattern)
		p := MustCompile(one)
		if p.onepass == nil || re.onepass != nil {
			t.Fatalf("row %d: unexpected engine selection for %q and %q", i, pattern, one)
		}
		if longest == 1 {
			re.Longest()
		}
		count := caps * p.matchcap
		var dst []int
		switch mode {
		case 1:
			dst = []int{}
		case 2:
			dst = []int{99}
		}
		var ib, oneBytes []byte
		in, oneIn := text, oneText
		if bytes == 1 {
			ib, oneBytes = []byte(text), []byte(oneText)
			in, oneIn = "", ""
		}
		found := p.doOnePass(nil, oneBytes, oneIn, pos, count, dst)
		m := re.doMatch(nil, ib, in)
		mOne := p.doMatch(nil, oneBytes, oneIn)
		if pos == 0 && count > 0 {
			want := p.FindStringSubmatchIndex(oneText)
			if (found == nil) != (want == nil) || found != nil && !slices.Equal(p.pad(found[len(dst):]), want) {
				t.Fatalf("row %d: one-pass capture control differs", i)
			}
		}
		if m != (re.FindStringIndex(text) != nil) || mOne != (p.FindStringIndex(oneText) != nil) {
			t.Fatalf("row %d: Boolean result differs from the public index query", i)
		}
		fmt.Fprintf(&output, "%d | %d | %s\n", executeFlag(m), executeFlag(mOne), executeInts(found))
		fmt.Fprintf(&programs, "%d %d %d %d %d %d %d %d %d %d %d %d %d %d", longest,
			re.prog.Start, re.cond, re.minInputLen, len(text), p.onepass.Start, p.cond, p.prefixEnd,
			len(p.prefix), pos, count, mode, len(oneText), len(re.prog.Inst))
		for _, s := range []string{text, p.prefix, oneText} {
			for _, b := range []byte(s) {
				fmt.Fprintf(&programs, " %d", b)
			}
		}
		for _, inst := range re.prog.Inst {
			executeInst(&programs, inst, nil)
		}
		for _, inst := range p.onepass.Inst {
			executeInst(&programs, inst.Inst, inst.Next)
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
