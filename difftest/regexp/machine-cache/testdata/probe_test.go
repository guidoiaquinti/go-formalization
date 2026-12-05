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

func cacheFlag(value bool) int {
	if value {
		return 1
	}
	return 0
}

func TestGoLeanRegexpMachineCache(t *testing.T) {
	// Keep an explicitly inserted pool entry available until this case
	// reads it. Collect only between cases, when all pools are empty.
	defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(1))
	defer debug.SetGCPercent(debug.SetGCPercent(-1))
	dir := os.Getenv("GOLEAN_REGEXP_MACHINE_CACHE_DIR")
	data, err := os.ReadFile(filepath.Join(dir, "input"))
	if err != nil {
		t.Fatal(err)
	}
	makeCapture := func(length, capacity int) []int {
		values := make([]int, capacity)
		for j := range values {
			values[j] = 100 + j
		}
		return values[:length]
	}
	makeQueue := func(n int) queue {
		if n == 0 {
			return queue{}
		}
		return queue{sparse: make([]uint32, n), dense: make([]entry, n, n+1)}
	}
	shape := func(values []int) string { return fmt.Sprintf("%d:%d", len(values), cap(values)) }
	showQueue := func(q queue) string { return fmt.Sprintf("%d:%d:%d", len(q.sparse), len(q.dense), cap(q.dense)) }
	render := func(m *machine) string {
		threads := make([]string, len(m.pool))
		for i, thread := range m.pool {
			threads[i] = shape(thread.cap)
		}
		byteState := len(m.inputs.bytes.str)
		if m.inputs.bytes.str == nil {
			byteState = -1
		}
		return fmt.Sprintf("%d %d %s %s %s %s %d %d %d %d %d", cacheFlag(m.re != nil), cacheFlag(m.p != nil),
			shape(m.matchcap), strings.Join(threads, ","), showQueue(m.q0), showQueue(m.q1),
			byteState, cacheFlag(m.inputs.reader.r != nil), len(m.inputs.string.str), m.inputs.reader.pos, cacheFlag(m.inputs.reader.atEOT))
	}
	var output strings.Builder
	for i, row := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		if i%2048 == 0 {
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
		found, slot, instructions, wanted, length, capacity, threads := number(0), number(1), number(2), number(3), number(4), number(5), number(6)
		re := &Regexp{mpool: slot, matchcap: wanted, prog: &syntax.Prog{Inst: make([]syntax.Inst, instructions)}}
		makeMachine := func() *machine {
			m := &machine{re: &Regexp{}, p: &syntax.Prog{}, matchcap: makeCapture(length, capacity), q0: makeQueue(number(7)), q1: makeQueue(number(8))}
			for range threads {
				m.pool = append(m.pool, &thread{cap: makeCapture(1, 2)})
			}
			if n := number(9); n >= 0 {
				m.inputs.bytes.str = make([]byte, n)
			}
			if number(10) != 0 {
				m.inputs.reader.r = strings.NewReader("a")
			}
			m.inputs.reader.pos, m.inputs.reader.atEOT = 17, true
			m.inputs.string.str = strings.Repeat("x", number(11))
			return m
		}
		var old *machine
		if found == 1 {
			old = makeMachine()
			matchPool[slot].Put(old)
		}
		m := re.get()
		if m.re != re || m.p != re.prog || (old == m) != (found == 1) {
			t.Fatalf("row %d: get did not install the requested regexp/program or reuse the staged machine", i)
		}
		if wanted > capacity || found == 0 {
			checkZeros := func(values []int) {
				for _, x := range values {
					if x != 0 {
						t.Fatalf("row %d: new captures were not zero", i)
					}
				}
			}
			checkZeros(m.matchcap)
			for _, thread := range m.pool {
				checkZeros(thread.cap)
			}
		} else {
			for j, x := range m.matchcap[:cap(m.matchcap)] {
				if x != 100+j {
					t.Fatalf("row %d: get changed existing captures", i)
				}
			}
		}
		got := fmt.Sprintf("%d %s", cacheFlag(old == m), render(m))
		m = makeMachine()
		re.put(m)
		if matchPool[(slot+1)%len(matchPool)].Get() != nil || matchPool[slot].Get() != m {
			t.Fatalf("row %d: put did not deposit the machine in its selected pool", i)
		}
		if m.re != nil || m.p != nil {
			t.Fatalf("row %d: put retained regexp or program references", i)
		}
		fmt.Fprintf(&output, "%s | %d %s\n", got, slot, render(m))
	}
	if err := os.WriteFile(filepath.Join(dir, "output"), []byte(output.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
