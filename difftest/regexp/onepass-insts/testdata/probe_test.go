package regexp

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"regexp/syntax"
	"strconv"
	"strings"
	"testing"
)

func onePassWords[T ~byte | ~int32 | ~uint32](xs []T) string {
	parts := make([]string, len(xs))
	for i, x := range xs {
		parts[i] = strconv.FormatInt(int64(x), 10)
	}
	return "[" + strings.Join(parts, ",") + "]"
}

func describeOnePassInsts(code []onePassInst) string {
	parts := make([]string, len(code))
	for i, inst := range code {
		next := "nil"
		if inst.Next != nil {
			next = onePassWords(inst.Next)
		}
		parts[i] = fmt.Sprintf("%d:%d:%d:%s:%s", inst.Op, inst.Out, inst.Arg, onePassWords(inst.Rune), next)
	}
	return strings.Join(parts, ";")
}

func TestGoLeanRegexpOnePassInsts(t *testing.T) {
	dir := os.Getenv("GOLEAN_REGEXP_ONEPASS_INSTS_DIR")
	input, err := os.ReadFile(filepath.Join(dir, "input"))
	if err != nil {
		t.Fatal(err)
	}
	var output strings.Builder
	for i, row := range strings.Split(strings.TrimSpace(string(input)), "\n") {
		fields := strings.Fields(row)
		number := func(n int) int {
			x, err := strconv.Atoi(fields[n])
			if err != nil {
				t.Fatalf("row %d: %v", i, err)
			}
			return x
		}
		op := iop(&syntax.Inst{Op: syntax.InstOp(number(0))})
		flavor, r, extra := number(1), rune(number(2)), rune(number(3))
		prefixProgram := &syntax.Prog{Inst: []syntax.Inst{
			{Op: syntax.InstEmptyWidth, Out: 1, Arg: uint32(syntax.EmptyBeginText), Rune: []rune{r}},
			{Op: syntax.InstRune, Out: 2, Rune: []rune{r}},
			{Op: syntax.InstEmptyWidth, Out: 3, Arg: uint32(syntax.EmptyEndText), Rune: []rune{extra}},
			{Op: syntax.InstMatch, Out: 4, Rune: []rune{r}},
			{Op: syntax.InstEmptyWidth, Out: 5, Arg: uint32(syntax.EmptyEndText)},
			{Op: syntax.InstMatch}}}
		switch flavor {
		case 0:
			prefixProgram.Inst[0].Op = syntax.InstMatch
		case 1:
			prefixProgram.Inst[0].Op = syntax.InstRune
		case 3:
			prefixProgram.Inst[2].Arg = 0
		case 4:
			prefixProgram.Inst[1].Op = syntax.InstNop
			prefixProgram.Inst[2].Op = syntax.InstRune1
			prefixProgram.Inst[2].Arg = uint32(syntax.FoldCase)
		case 5:
			prefixProgram.Inst[1].Rune = []rune{0xfffd}
		case 6:
			prefixProgram.Inst[1].Op = syntax.InstMatch
		case 7:
			prefixProgram.Inst[1].Op = syntax.InstNop
			prefixProgram.Inst[2].Op = syntax.InstRune1
			prefixProgram.Inst[3].Op = syntax.InstRune
		}
		pre, complete, pc := onePassPrefix(prefixProgram)
		if flavor == 0 && (pre != "" || !complete || pc != 0) {
			t.Fatalf("row %d: direct match prefix changed", i)
		}
		completeFlag := 0
		if complete {
			completeFlag = 1
		}
		var runes []rune
		switch number(6) {
		case 1:
			runes = []rune{r}
		case 2:
			runes = []rune{'A', 'Z', 'a', 'z'}
		}
		instruction := &onePassInst{Inst: syntax.Inst{Op: syntax.InstOp(number(5)), Out: 99,
			Arg: uint32(number(7)), Rune: runes}, Next: []uint32{3, 5}}
		query := rune(number(4))
		target := onePassNext(instruction, query)
		if instruction.MatchRunePos(query) < 0 && instruction.Op == syntax.InstAltMatch && target != instruction.Out {
			t.Fatalf("row %d: AltMatch missed rune without taking its fallback", i)
		}
		original := &syntax.Prog{Start: 0, NumCap: 2}
		for j := 8; j < len(fields); j += 4 {
			original.Inst = append(original.Inst, syntax.Inst{Op: syntax.InstOp(number(j)),
				Out: uint32(number(j + 1)), Arg: uint32(number(j + 2)), Rune: []rune{rune(number(j + 3))}})
		}
		saved := append([]syntax.Inst(nil), original.Inst...)
		copied := onePassCopy(original)
		if copied.Start != original.Start || copied.NumCap != original.NumCap || !reflect.DeepEqual(saved, original.Inst) {
			t.Fatalf("row %d: copy patched original or changed metadata", i)
		}
		changed := &onePassProg{Inst: make([]onePassInst, len(original.Inst))}
		for j, old := range original.Inst {
			old.Op, old.Out = syntax.InstRune, 19
			changed.Inst[j] = onePassInst{Inst: old, Next: []uint32{22}}
		}
		cleanupOnePass(changed, original)
		fmt.Fprintf(&output, "%d | %d | %s %d %d | %s | %s\n", op, target, onePassWords([]byte(pre)),
			completeFlag, pc, describeOnePassInsts(copied.Inst), describeOnePassInsts(changed.Inst))
	}
	if err := os.WriteFile(filepath.Join(dir, "output"), []byte(output.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
