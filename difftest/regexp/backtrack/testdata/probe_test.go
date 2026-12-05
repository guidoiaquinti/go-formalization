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

func backtrackInts(items []int) string {
	if items == nil {
		return "nil"
	}
	parts := make([]string, len(items))
	for i, item := range items {
		parts[i] = strconv.Itoa(item)
	}
	return "[" + strings.Join(parts, ",") + "]"
}

func TestGoLeanRegexpBacktrack(t *testing.T) {
	impossible := &Regexp{cond: ^syntax.EmptyOp(0)}
	if impossible.backtrack(nil, "a", 0, 2, nil) != nil {
		t.Fatal("impossible conditions produced a match")
	}
	atMatch := MustCompile("")
	matchPC := slices.IndexFunc(atMatch.prog.Inst, func(i syntax.Inst) bool {
		return i.Op == syntax.InstMatch
	})
	var empty bitState
	empty.reset(atMatch.prog, 0, 0)
	if matchPC < 0 || !atMatch.tryBacktrack(&empty, &inputString{}, uint32(matchPC), 0) {
		t.Fatal("capture-free visit to InstMatch failed")
	}
	dir := os.Getenv("GOLEAN_REGEXP_BACKTRACK_DIR")
	fixtures, err := os.ReadFile(filepath.Join(dir, "input"))
	if err != nil {
		t.Fatal(err)
	}
	var output, programs strings.Builder
	for i, row := range strings.Split(strings.TrimSpace(string(fixtures)), "\n") {
		var pattern, text string
		var longest, pos, caps, dest, useBytes int
		_, err := fmt.Sscanf(row, "%q %q %d %d %d %d %d", &pattern, &text, &longest, &pos, &caps, &dest, &useBytes)
		if err != nil {
			t.Fatalf("row %d: %v", i, err)
		}
		re := MustCompile(pattern)
		if longest == 1 {
			re.Longest()
		}
		count := []int{0, 2, re.prog.NumCap}[caps]
		var dst []int
		if dest == 1 {
			dst = []int{}
		} else if dest == 2 {
			dst = []int{99}
		}
		var b []byte
		s := text
		var in input = &inputString{str: text}
		if useBytes == 1 {
			b, s = []byte(text), ""
			in = &inputBytes{str: b}
		}
		// Isolate match semantics from literal-prefix skipping.
		bt := *re
		bt.prefix = ""
		found := bt.backtrack(b, s, pos, count, dst)
		var state bitState
		state.reset(re.prog, len(text), count)
		if count > 0 {
			state.cap[0] = pos
		}
		var direct []int
		if re.tryBacktrack(&state, in, uint32(re.prog.Start), pos) {
			direct = append([]int{}, state.matchcap...)
		}
		if pos == 0 && count > 0 {
			want := re.FindStringSubmatchIndex(text)
			if want != nil && count < len(want) {
				want = want[:count]
			}
			if (found == nil) != (want == nil) || found != nil && !slices.Equal(found[len(dst):], want) {
				t.Fatalf("row %d: backtracking result differs from the public index query", i)
			}
		}
		fmt.Fprintf(&output, "%s %s\n", backtrackInts(found), backtrackInts(direct))
		fmt.Fprintf(&programs, "%d %d %d %d %d %d %d", re.prog.Start, re.cond, longest, count, pos, dest, len(text))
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
