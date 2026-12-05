package regexp

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp/syntax"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

func machineStateFlag(value bool) int {
	if value {
		return 1
	}
	return 0
}

func machineStateInit(m *machine, n int) (ok bool) {
	defer func() {
		if p := recover(); p != nil {
			if _, valid := p.(runtime.Error); !valid || !strings.Contains(fmt.Sprint(p), "slice bounds out of range") {
				panic(p)
			}
			ok = false
		}
	}()
	m.init(n)
	return true
}

func TestGoLeanRegexpMachineState(t *testing.T) {
	dir := os.Getenv("GOLEAN_REGEXP_MACHINE_STATE_DIR")
	data, err := os.ReadFile(filepath.Join(dir, "input"))
	if err != nil {
		t.Fatal(err)
	}
	makeCapture := func(length, capacity int) []int {
		if capacity < 0 {
			return nil
		}
		values := make([]int, capacity)
		for j := range values {
			values[j] = 100 + j
		}
		return values[:length]
	}
	shape := func(values []int) string {
		capacity := cap(values)
		if values == nil {
			capacity = -1
		}
		return fmt.Sprintf("%d:%d", capacity, len(values))
	}
	var output strings.Builder
	inst := []*syntax.Inst{nil, {Op: syntax.InstMatch}}
	for i, row := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		fields := strings.Fields(row)
		number := func(n int) int {
			x, err := strconv.Atoi(fields[n])
			if err != nil {
				t.Fatalf("row %d: %v", i, err)
			}
			return x
		}
		before, after, op := rune(number(0)), rune(number(1)), syntax.EmptyOp(number(2))
		flag := newLazyFlag(before, after).match(op)
		if allowed := syntax.EmptyOpContext(before, after); flag != (allowed&op == op) {
			t.Fatalf("row %d: lazy flags differ from syntax.EmptyOpContext", i)
		}
		count := number(7)
		makeMachine := func() (*machine, map[*thread]int) {
			m := &machine{matchcap: makeCapture(number(3), number(4))}
			ids := map[*thread]int{}
			for j := range count {
				first := 8 + 2*j
				thread := &thread{inst: inst[1], cap: makeCapture(number(first), number(first+1))}
				m.pool = append(m.pool, thread)
				ids[thread] = j + 1
			}
			return m, ids
		}
		describe := func(m *machine, ids map[*thread]int) string {
			parts := make([]string, len(m.pool))
			for j, thread := range m.pool {
				parts[j] = fmt.Sprintf("%d:%s", ids[thread], shape(thread.cap))
			}
			return strings.Join(parts, ",")
		}
		m, ids := makeMachine()
		ok := machineStateInit(m, number(5))
		captureSlices := [][]int{m.matchcap}
		for _, thread := range m.pool {
			captureSlices = append(captureSlices, thread.cap)
		}
		for _, vals := range captureSlices {
			for j, v := range vals[:cap(vals)] {
				if v != 100+j {
					t.Fatalf("row %d: init mutated capture storage", i)
				}
			}
		}
		initOut := fmt.Sprintf("%d %s %s", machineStateFlag(ok), shape(m.matchcap), describe(m, ids))
		m, ids = makeMachine()
		instruction := number(6)
		allocated := m.alloc(inst[instruction])
		if allocated.inst != inst[instruction] {
			t.Fatalf("row %d: alloc did not install selected instruction", i)
		}
		if count == 0 {
			for _, v := range allocated.cap[:cap(allocated.cap)] {
				if v != 0 {
					t.Fatalf("row %d: fresh captures not zeroed", i)
				}
			}
		} else if ids[allocated] != count {
			t.Fatalf("row %d: alloc did not pop the last pooled thread", i)
		}
		allocOut := fmt.Sprintf("%d %s %d %s", ids[allocated], shape(allocated.cap), instruction, describe(m, ids))
		m, ids = makeMachine()
		q := queue{sparse: []uint32{1, 2}}
		for j := 8 + 2*count; j < len(fields); j++ {
			var current *thread
			if identifier := number(j); identifier != 0 {
				current = new(thread)
				ids[current] = identifier
			}
			q.dense = append(q.dense, entry{pc: uint32(j), t: current})
		}
		oldDense := q.dense
		m.clear(&q)
		if len(q.dense) != 0 || cap(q.dense) != cap(oldDense) || q.sparse[0] != 1 || q.sparse[1] != 2 {
			t.Fatalf("row %d: clear changed queue backing or sparse data", i)
		}
		if len(oldDense) > 0 && &q.dense[:len(oldDense)][0] != &oldDense[0] {
			t.Fatalf("row %d: clear replaced dense backing", i)
		}
		pool := make([]string, len(m.pool))
		for j, t := range m.pool {
			pool[j] = strconv.Itoa(ids[t])
		}
		fmt.Fprintf(&output, "%d | %s | %s | %s %d\n", machineStateFlag(flag), initOut, allocOut, strings.Join(pool, ","), len(q.dense))
	}
	if err := os.WriteFile(filepath.Join(dir, "output"), []byte(output.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
