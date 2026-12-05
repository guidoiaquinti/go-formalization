package regexp

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp/syntax"
	"strconv"
	"strings"
	"testing"
)

func compileOnePassWords[T ~int32 | ~uint32](xs []T) string {
	parts := make([]string, len(xs))
	for i, x := range xs {
		parts[i] = strconv.FormatInt(int64(x), 10)
	}
	return "[" + strings.Join(parts, ",") + "]"
}

func describeCompiledOnePass(p *onePassProg) string {
	if p == nil {
		return "nil"
	}
	parts := make([]string, len(p.Inst))
	for i, inst := range p.Inst {
		next := "nil"
		if inst.Next != nil {
			next = compileOnePassWords(inst.Next)
		}
		parts[i] = fmt.Sprintf("%d:%d:%d:%s:%s", inst.Op, inst.Out, inst.Arg, compileOnePassWords(inst.Rune), next)
	}
	return strings.Join(parts, ";")
}

func TestGoLeanRegexpCompileOnePass(t *testing.T) {
	dir := os.Getenv("GOLEAN_REGEXP_COMPILE_ONEPASS_DIR")
	input, err := os.ReadFile(filepath.Join(dir, "input"))
	if err != nil {
		t.Fatal(err)
	}
	var output, programs strings.Builder
	foundLong, foundNoStart := false, false
	for i, row := range strings.Split(strings.TrimSpace(string(input)), "\n") {
		pattern, err := strconv.Unquote(row)
		if err != nil {
			t.Fatalf("row %d: %v", i, err)
		}
		tree, err := syntax.Parse(pattern, syntax.Perl)
		if err != nil {
			t.Fatalf("row %d (%q): %v", i, pattern, err)
		}
		prog, err := syntax.Compile(tree.Simplify())
		if err != nil {
			t.Fatalf("row %d: %v", i, err)
		}
		if pattern == "<no-start>" {
			prog = &syntax.Prog{Inst: []syntax.Inst{{Op: syntax.InstFail}}}
		}
		compiled := compileOnePass(prog)
		made := makeOnePass(onePassCopy(prog))
		if pattern == "^a$" && (compiled == nil || made == nil) || pattern == "a" && compiled != nil {
			t.Fatalf("row %d: anchored or unanchored literal admission changed", i)
		}
		if len(prog.Inst) >= 1000 {
			foundLong = true
			if made != nil {
				t.Fatalf("row %d: overlong program accepted", i)
			}
		}
		if prog.Start == 0 {
			foundNoStart = true
			if compiled != nil {
				t.Fatalf("row %d: no-start program accepted", i)
			}
		}
		for _, p := range []*onePassProg{compiled, made} {
			if p != nil && (p.Start != prog.Start || p.NumCap != prog.NumCap || len(p.Inst) != len(prog.Inst)) {
				t.Fatalf("row %d: one-pass compiler changed program metadata", i)
			}
		}
		fmt.Fprint(&programs, prog.Start)
		for _, inst := range prog.Inst {
			fmt.Fprintf(&programs, " %d %d %d %d", inst.Op, inst.Out, inst.Arg, len(inst.Rune))
			for _, r := range inst.Rune {
				fmt.Fprintf(&programs, " %d", r)
			}
		}
		fmt.Fprintln(&programs)
		fmt.Fprintf(&output, "%s | %s\n", describeCompiledOnePass(compiled), describeCompiledOnePass(made))
	}
	if !foundLong || !foundNoStart {
		t.Fatalf("missing boundary fixture: long=%t no-start=%t", foundLong, foundNoStart)
	}
	if err := os.WriteFile(filepath.Join(dir, "programs"), []byte(programs.String()), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "output"), []byte(output.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
