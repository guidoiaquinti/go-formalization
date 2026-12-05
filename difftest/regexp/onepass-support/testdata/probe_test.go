package regexp

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func onePassSupportWords[T ~byte | ~int | ~int32 | ~uint32](xs []T) string {
	parts := make([]string, len(xs))
	for i, x := range xs {
		parts[i] = strconv.FormatInt(int64(x), 10)
	}
	return "[" + strings.Join(parts, ",") + "]"
}

func onePassSupportFlag(value bool) int {
	if value {
		return 1
	}
	return 0
}

func checkedRuneMerge(left, right []rune, leftPC, rightPC uint32) (runes []rune, targets []uint32, failed bool) {
	defer func() {
		if p := recover(); p != nil {
			if p != "mergeRuneSets odd length []rune" {
				panic(p)
			}
			failed = true
		}
	}()
	runes, targets = mergeRuneSets(&left, &right, leftPC, rightPC)
	return
}

func TestGoLeanRegexpOnePassSupport(t *testing.T) {
	defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(1))
	defer debug.SetGCPercent(debug.SetGCPercent(-1))
	dir := os.Getenv("GOLEAN_REGEXP_ONEPASS_SUPPORT_DIR")
	input, err := os.ReadFile(filepath.Join(dir, "input"))
	if err != nil {
		t.Fatal(err)
	}
	render := func(m *onePassMachine) string {
		size := len(m.inputs.bytes.str)
		if m.inputs.bytes.str == nil {
			size = -1
		}
		return fmt.Sprintf("%d %d %d %d %d %s", size, onePassSupportFlag(m.inputs.reader.r != nil),
			len(m.inputs.string.str), m.inputs.reader.pos, onePassSupportFlag(m.inputs.reader.atEOT),
			onePassSupportWords(m.matchcap))
	}
	var output strings.Builder
	for i, row := range strings.Split(strings.TrimSpace(string(input)), "\n") {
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
		makeMachine := func() *onePassMachine {
			m := &onePassMachine{matchcap: make([]int, number(4))}
			for j := range m.matchcap {
				m.matchcap[j] = j
			}
			if n := number(1); n >= 0 {
				m.inputs.bytes.str = make([]byte, n)
			}
			if number(2) == 1 {
				m.inputs.reader.r = strings.NewReader("a")
			}
			m.inputs.string.str = strings.Repeat("x", number(3))
			m.inputs.reader.pos, m.inputs.reader.atEOT = 7, true
			return m
		}
		var prior *onePassMachine
		if number(0) == 1 {
			prior = makeMachine()
			onePassPool.Put(prior)
		}
		state := newOnePassMachine()
		if (prior == state) != (number(0) == 1) {
			t.Fatalf("row %d: one-pass machine did not reflect staged availability", i)
		}
		cache := fmt.Sprintf("%d %s", onePassSupportFlag(prior == state), render(state))
		state = makeMachine()
		captures := slices.Clone(state.matchcap)
		freeOnePassMachine(state)
		if onePassPool.Get() != state || !slices.Equal(captures, state.matchcap) {
			t.Fatalf("row %d: machine was not returned unchanged except for input clearing", i)
		}
		freed := render(state)
		leftLen, rightLen := number(7), number(8)
		left, right := make([]rune, leftLen), make([]rune, rightLen)
		for j := range left {
			left[j] = rune(number(9 + j))
		}
		for j := range right {
			right[j] = rune(number(9 + leftLen + j))
		}
		lpc, rpc := uint32(number(5)), uint32(number(6))
		runes, targets, panicked := checkedRuneMerge(left, right, lpc, rpc)
		mergeOut := "panic"
		if panicked != (leftLen%2 != 0 || rightLen%2 != 0) {
			t.Fatalf("row %d: odd-runelist panic mismatch", i)
		}
		if !panicked {
			type interval struct {
				low, high rune
				pc        uint32
			}
			var spans []interval
			for i := 0; i < len(left); i += 2 {
				spans = append(spans, interval{left[i], left[i+1], lpc})
			}
			for i := 0; i < len(right); i += 2 {
				spans = append(spans, interval{right[i], right[i+1], rpc})
			}
			slices.SortFunc(spans, func(a, b interval) int { return int(a.low - b.low) })
			var want []rune
			var wantTargets []uint32
			for j, span := range spans {
				if j > 0 && span.low <= spans[j-1].high {
					want = nil
					wantTargets = []uint32{0xffffffff}
					break
				}
				want = append(want, span.low, span.high)
				wantTargets = append(wantTargets, span.pc)
			}
			if !slices.Equal(runes, want) || !slices.Equal(targets, wantTargets) || runes == nil || targets == nil {
				t.Fatalf("row %d: unexpected merged ranges or targets", i)
			}
			mergeOut = onePassSupportWords(runes) + " " + onePassSupportWords(targets)
		}
		payload := make([]byte, len(fields)-9-leftLen-rightLen)
		for j := range payload {
			payload[j] = byte(number(9 + leftLen + rightLen + j))
		}
		quoted := quote(string(payload))
		restored, err := strconv.Unquote(quoted)
		if err != nil || restored != string(payload) {
			t.Fatalf("row %d: quote did not preserve source bytes", i)
		}
		fmt.Fprintf(&output, "%s | %s | %s | %s\n", mergeOut, cache, freed, onePassSupportWords([]byte(quoted)))
	}
	if err := os.WriteFile(filepath.Join(dir, "output"), []byte(output.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
