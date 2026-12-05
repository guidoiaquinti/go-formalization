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

func machineMatchInts(xs []int) string {
	parts := make([]string, len(xs))
	for i, x := range xs {
		parts[i] = strconv.Itoa(x)
	}
	return "[" + strings.Join(parts, ",") + "]"
}

func machineMatchQueue(q queue) string {
	entries := make([]string, len(q.dense))
	for i, e := range q.dense {
		cap := "nil"
		if e.t != nil {
			cap = machineMatchInts(e.t.cap)
		}
		entries[i] = fmt.Sprintf("%d:%s", e.pc, cap)
	}
	return strings.Join(entries, ";")
}

func machineMatchFlag(b bool) int {
	if b {
		return 1
	}
	return 0
}

func TestGoLeanRegexpMachineMatch(t *testing.T) {
	impossible := &machine{re: &Regexp{cond: ^syntax.EmptyOp(0)}, matchcap: []int{77, 77}}
	if impossible.match(nil, 0) || !slices.Equal(impossible.matchcap, []int{77, 77}) {
		t.Fatal("impossible match did not preserve the capture array")
	}
	dir := os.Getenv("GOLEAN_REGEXP_MACHINE_MATCH_DIR")
	input, err := os.ReadFile(filepath.Join(dir, "input"))
	if err != nil {
		t.Fatal(err)
	}
	var output, programs strings.Builder
	for i, row := range strings.Split(strings.TrimSpace(string(input)), "\n") {
		var pattern, text string
		var longest, position, pc, useCaps int
		_, err := fmt.Sscanf(row, "%q %q %d %d %d %d", &pattern, &text, &longest, &position, &pc, &useCaps)
		if err != nil {
			t.Fatalf("row %d: %v", i, err)
		}
		re, err := Compile(pattern)
		if err != nil {
			t.Fatalf("row %d: %v", i, err)
		}
		if longest == 1 {
			re.Longest()
		}
		count := 0
		if useCaps == 1 {
			count = re.matchcap
		}
		// Isolate the ordinary NFA path. This fixture keeps prefix
		// acceleration and engine selection outside the comparison.
		nfa := *re
		nfa.prefix = ""
		pc %= len(re.prog.Inst)
		makeQueue := func() queue {
			return queue{sparse: make([]uint32, len(re.prog.Inst)), dense: make([]entry, 0, len(re.prog.Inst))}
		}
		makeMachine := func(value int) *machine {
			initial := make([]int, count)
			for i := range initial {
				initial[i] = value
			}
			return &machine{re: &nfa, p: nfa.prog, matchcap: initial, q0: makeQueue(), q1: makeQueue()}
		}
		stepMachine := makeMachine(-1)
		in := &inputString{str: text}
		context := in.context(position)
		rune, width := in.step(position)
		nextRune, _ := in.step(position + width)
		captures := slices.Clone(stepMachine.matchcap)
		if len(captures) > 0 {
			captures[0] = position
		}
		saved := slices.Clone(captures)
		stepMachine.add(&stepMachine.q0, uint32(pc), position, captures, &context, nil)
		if !slices.Equal(saved, captures) {
			t.Fatalf("row %d: add failed to restore caller captures", i)
		}
		added := machineMatchQueue(stepMachine.q0)
		flag := newLazyFlag(rune, nextRune)
		stepMachine.step(&stepMachine.q0, &stepMachine.q1, position, position+width, rune, &flag)
		if len(stepMachine.q0.dense) != 0 {
			t.Fatalf("row %d: step did not drain its ready queue", i)
		}
		stepped := fmt.Sprintf("%d %s %s", machineMatchFlag(stepMachine.matched), machineMatchInts(stepMachine.matchcap), machineMatchQueue(stepMachine.q1))
		m := makeMachine(77)
		matched := m.match(in, position)
		if position == 0 {
			want := re.FindStringSubmatchIndex(text)
			if matched != (want != nil) || matched && useCaps == 1 && !slices.Equal(re.pad(slices.Clone(m.matchcap)), want) {
				t.Fatalf("row %d: forced NFA match and public matcher differ for %q / %q", i, pattern, text)
			}
		}
		fmt.Fprintf(&output, "%s | %s | %d %s\n", added, stepped, machineMatchFlag(matched), machineMatchInts(m.matchcap))
		fmt.Fprintf(&programs, "%d %d %d %d %d %d %d", longest, re.prog.Start, re.cond, count, position, pc, len(text))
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
