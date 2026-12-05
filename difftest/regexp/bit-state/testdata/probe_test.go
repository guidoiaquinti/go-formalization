package regexp

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp/syntax"
	"runtime"
	"runtime/debug"
	"strconv"
	"strings"
	"testing"
)

func bitStateFlag(value bool) int {
	if value {
		return 1
	}
	return 0
}

func showBitState(b *bitState) string {
	xs := make([]string, len(b.visited))
	for i, w := range b.visited {
		xs[i] = strconv.FormatUint(uint64(w), 10)
	}
	jobs := make([]string, len(b.jobs))
	for i, j := range b.jobs {
		jobs[i] = fmt.Sprintf("%d:%d:%d", j.pc, j.pos, bitStateFlag(j.arg))
	}
	return "[" + strings.Join(xs, ",") + "] [" + strings.Join(jobs, ",") + "]"
}

func bitStateMax(prog *syntax.Prog) (out string) {
	defer func() {
		if p := recover(); p != nil {
			if _, ok := p.(runtime.Error); !ok || fmt.Sprint(p) != "runtime error: integer divide by zero" {
				panic(p)
			}
			out = "panic"
		}
	}()
	return strconv.Itoa(maxBitStateLen(prog))
}

func TestGoLeanRegexpBitState(t *testing.T) {
	defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(1))
	defer debug.SetGCPercent(debug.SetGCPercent(-1))
	dir := os.Getenv("GOLEAN_REGEXP_BIT_STATE_DIR")
	data, err := os.ReadFile(filepath.Join(dir, "input"))
	if err != nil {
		t.Fatal(err)
	}
	makeCapture := func(n int) []int {
		values := make([]int, n)
		for j := range values {
			values[j] = 100 + j
		}
		return values
	}
	shape := func(length, capacity int) string { return fmt.Sprintf("%d:%d", length, capacity) }
	var output strings.Builder
	for i, row := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		if i%512 == 0 {
			runtime.GC()
		}
		fields := strings.Fields(row)
		number := func(n int) int {
			x, err := strconv.Atoi(fields[n])
			if err != nil {
				t.Fatalf("row %d: %v", i, err)
			}
			return x
		}
		var old *bitState
		if number(0) == 1 {
			old = &bitState{end: 17}
			bitStatePool.Put(old)
		}
		state := newBitState()
		if (old == state) != (number(0) == 1) {
			t.Fatalf("row %d: unexpected bit-state pool hit or miss", i)
		}
		cache := fmt.Sprintf("%d %d", bitStateFlag(old == state), state.end)
		state.inputs.reader.pos, state.inputs.reader.atEOT = 7, true
		if n := number(13); n >= 0 {
			state.inputs.bytes.str = make([]byte, n)
		}
		if number(14) == 1 {
			state.inputs.reader.r = strings.NewReader("a")
		}
		state.inputs.string.str = strings.Repeat("x", number(15))
		freeBitState(state)
		if bitStatePool.Get() != state {
			t.Fatalf("row %d: freeBitState did not deposit the machine", i)
		}
		oldBytes := len(state.inputs.bytes.str)
		if state.inputs.bytes.str == nil {
			oldBytes = -1
		}
		freed := fmt.Sprintf("%d %d %d %d %d", oldBytes, bitStateFlag(state.inputs.reader.r != nil),
			len(state.inputs.string.str), state.inputs.reader.pos, bitStateFlag(state.inputs.reader.atEOT))
		prog := &syntax.Prog{Inst: make([]syntax.Inst, number(1))}
		progEnd, ncap := number(2), number(3)
		reset := &bitState{jobs: make([]job, number(4)), visited: make([]uint32, number(5)),
			cap: makeCapture(number(6)), matchcap: makeCapture(number(7))}
		for j := range reset.visited {
			reset.visited[j] = 0xffffffff
		}
		reset.reset(prog, progEnd, ncap)
		for _, w := range reset.visited {
			if w != 0 {
				t.Fatalf("row %d: reset left a visited bit set", i)
			}
		}
		for _, caps := range [][]int{reset.cap, reset.matchcap} {
			for _, x := range caps {
				if x != -1 {
					t.Fatalf("row %d: reset did not mark capture as unmatched", i)
				}
			}
		}
		if len(reset.jobs) != 0 {
			t.Fatalf("row %d: reset left pending jobs", i)
		}
		resetOut := fmt.Sprintf("%d %s %s %s %s", reset.end, shape(len(reset.jobs), cap(reset.jobs)),
			shape(len(reset.visited), cap(reset.visited)), shape(len(reset.cap), cap(reset.cap)), shape(len(reset.matchcap), cap(reset.matchcap)))
		makeVisit := func() *bitState {
			word := uint32(number(12))
			return &bitState{end: progEnd, visited: []uint32{word, word, word, word}, jobs: make([]job, 0, 2)}
		}
		pc, position := uint32(number(8)), number(9)
		visit := makeVisit()
		fresh := visit.shouldVisit(pc, position)
		again := visit.shouldVisit(pc, position)
		if again {
			t.Fatalf("row %d: repeated state was still fresh", i)
		}
		visitOut := fmt.Sprintf("%d %d %s", bitStateFlag(fresh), bitStateFlag(again), showBitState(visit))
		pushed := makeVisit()
		pushProg := &syntax.Prog{Inst: make([]syntax.Inst, int(pc)+1)}
		pushProg.Inst[pc].Op = syntax.InstMatch
		if number(10) == 1 {
			pushProg.Inst[pc].Op = syntax.InstFail
		}
		pushed.push(&Regexp{prog: pushProg}, pc, position, number(11) == 1)
		fmt.Fprintf(&output, "%s | %s | %s | %d | %s | %s | %s\n", cache, freed, bitStateMax(prog),
			bitStateFlag(shouldBacktrack(prog)), resetOut, visitOut, showBitState(pushed))
	}
	if err := os.WriteFile(filepath.Join(dir, "output"), []byte(output.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
