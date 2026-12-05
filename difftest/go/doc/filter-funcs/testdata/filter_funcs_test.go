package doc

import (
	"bufio"
	"fmt"
	"math/rand/v2"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
)

type filterFuncSample struct {
	id    int
	name  string
	reply int // -1 panics, 0 rejects, and 1 accepts
}

func observeFilterFuncs(view []*Func, filter Filter) (result []*Func, panicked bool) {
	defer func() { panicked = recover() != nil }()
	return filterFuncs(view, filter), false
}

func TestGoLeanFilterFuncs(t *testing.T) {
	file, err := os.Create(os.Getenv("GOLEAN_DOC_FILTER_FUNCS_ROWS"))
	if err != nil {
		t.Fatal(err)
	}
	out := bufio.NewWriter(file)
	emit := func(samples []filterFuncSample, length int, callback bool) {
		t.Helper()
		var backing []*Func
		if samples != nil {
			backing = make([]*Func, len(samples))
		}
		pointers := map[int]*Func{}
		ids := map[*Func]int{nil: 0}
		for i, s := range samples {
			if s.id == 0 {
				continue
			}
			if pointers[s.id] == nil {
				pointers[s.id] = &Func{Name: s.name}
				ids[pointers[s.id]] = s.id
			}
			backing[i] = pointers[s.id]
		}

		original := slices.Clone(backing)
		var visited []filterFuncSample
		var expectedCalls []string
		var selected []*Func
		wantPanic := false
		for i, s := range samples[:length] {
			if s.id == 0 || !callback {
				wantPanic = true
				break
			}
			visited = append(visited, s)
			expectedCalls = append(expectedCalls, s.name)
			if s.reply < 0 {
				wantPanic = true
				break
			}
			if s.reply != 0 {
				selected = append(selected, original[i])
			}
		}

		var calls []string
		var written []*Func
		var filter Filter
		if callback {
			filter = func(name string) bool {
				i := len(calls)
				if i >= len(visited) {
					t.Fatalf("unexpected callback %d with name %q", i, name)
				}
				if !slices.Equal(backing[:len(written)], written) ||
					!slices.Equal(backing[len(written):], original[len(written):]) {
					t.Fatalf("incorrect backing before callback %d", i)
				}
				calls = append(calls, name)
				s := visited[i]
				if s.reply < 0 {
					panic("filter callback stopped")
				}
				if s.reply != 0 {
					written = append(written, pointers[s.id])
					return true
				}
				return false
			}
		}
		result, panicked := observeFilterFuncs(backing[:length], filter)
		if panicked != wantPanic || !slices.Equal(calls, expectedCalls) ||
			!slices.Equal(backing[:len(selected)], selected) ||
			!slices.Equal(backing[len(selected):], original[len(selected):]) {
			t.Fatalf("filterFuncs mismatch: panic %t/%t, calls %q/%q, profile %+v", panicked, wantPanic, calls, expectedCalls, samples)
		}
		if !panicked {
			if (result == nil) != (backing == nil) || cap(result) != cap(backing) || !slices.Equal(result, selected) {
				t.Fatal("filterFuncs returned wrong slice view")
			}
			if cap(result) > 0 && &result[:cap(result)][0] != &backing[0] {
				t.Fatal("filterFuncs returned different backing storage")
			}
		}

		var input strings.Builder
		kind, callbackFlag := 0, 0
		if samples != nil {
			kind = 1
		}
		if callback {
			callbackFlag = 1
		}
		fmt.Fprintf(&input, "%d %d %d", kind, length, callbackFlag)
		for _, s := range samples {
			if s.id == 0 {
				input.WriteString(" -1")
				continue
			}
			fmt.Fprintf(&input, " %d %d %d", s.id, s.reply, len(s.name))
			for j := range len(s.name) {
				fmt.Fprintf(&input, " %d", s.name[j])
			}
		}
		count := "panic"
		if !wantPanic {
			count = strconv.Itoa(len(selected))
		}
		backingWire := "nil"
		if samples != nil {
			tags := make([]string, len(backing))
			for i, fd := range backing {
				tags[i] = strconv.Itoa(ids[fd])
			}
			backingWire = strings.Join(tags, ",")
		}
		callWire := make([]string, len(expectedCalls))
		for i, name := range expectedCalls {
			raw := make([]string, len(name))
			for j := range len(name) {
				raw[j] = strconv.Itoa(int(name[j]))
			}
			callWire[i] = strconv.Itoa(len(raw)) + ":" + strings.Join(raw, ",")
		}
		fmt.Fprintf(out, "%s~%s:%s@%s\n", input.String(), count, backingWire, strings.Join(callWire, "|"))
	}
	emit(nil, 0, false)
	emit([]filterFuncSample{}, 0, true)
	emit([]filterFuncSample{{1, "guard", 1}}, 0, false)
	emit([]filterFuncSample{{1, "unused", 1}}, 1, false)
	emit([]filterFuncSample{{1, "same", 0}, {2, "same", 1}, {2, "same", 1}, {3, "guard", 1}}, 3, true)
	emit([]filterFuncSample{{1, "rejected", 0}, {2, "\xff\x00", 1}, {3, "", -1}, {4, "unreached", 1}}, 4, true)
	emit([]filterFuncSample{{1, "rejected", 0}, {2, "accepted", 1}, {}, {3, "unreached", 1}}, 4, true)
	emit([]filterFuncSample{{}}, 1, false)
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for range 17_000 {
			samples := make([]filterFuncSample, rng.IntN(10))
			for i := range samples {
				if rng.IntN(10) == 0 {
					continue
				}
				name := make([]byte, rng.IntN(9))
				for j := range name {
					name[j] = byte(rng.Uint32())
				}
				reply := rng.IntN(5)
				switch {
				case reply == 0:
					reply = -1
				case reply == 1 || reply == 2:
					reply = 0
				default:
					reply = 1
				}
				samples[i] = filterFuncSample{i + 1, string(name), reply}
			}
			emit(samples, rng.IntN(len(samples)+1), rng.IntN(8) != 0)
		}
	}
	if err := out.Flush(); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
}
