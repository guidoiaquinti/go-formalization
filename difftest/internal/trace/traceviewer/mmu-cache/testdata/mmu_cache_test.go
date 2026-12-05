package traceviewer

import (
	"encoding/json"
	"errors"
	"fmt"
	"internal/trace"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
)

func TestGoLeanMMUCache(t *testing.T) {
	t.Run("concurrent-cache-fill", checkConcurrentMMUCache)
	data, err := os.ReadFile(os.Getenv("GOLEAN_TRACEVIEWER_MMU_CACHE_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	type request struct{ Flags, Mode, Token int }
	var cases []struct {
		Requests []request
		Want     string
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	sentinel := errors.New("injected MMU panic")
	var injectedErrors [32]error
	for i := range injectedErrors {
		injectedErrors[i] = fmt.Errorf("injected MMU error %d", i)
	}
	for i, tc := range cases {
		var asked request
		var calls []trace.UtilFlags
		m := mmu{cache: make(map[trace.UtilFlags]*mmuCacheEntry)}
		m.f = func(flags trace.UtilFlags) ([][]trace.MutatorUtil, error) {
			calls = append(calls, flags)
			switch asked.Mode {
			case 0:
				return [][]trace.MutatorUtil{{{Time: int64(asked.Token), Util: 1}, {Time: int64(asked.Token) + 100, Util: 1}}}, nil
			case 1:
				return nil, injectedErrors[asked.Token]
			default:
				panic(sentinel)
			}
		}
		curves := map[int]*trace.MMUCurve{}
		series := map[int]*trace.MutatorUtil{}
		var rows []string
		for _, r := range tc.Requests {
			asked = r
			before := len(calls)
			var util [][]trace.MutatorUtil
			var curve *trace.MMUCurve
			var err error
			recovered := func() (value any) {
				defer func() { value = recover() }()
				util, curve, err = m.get(trace.UtilFlags(r.Flags))
				return nil
			}()
			if recovered != nil && recovered != sentinel {
				t.Fatalf("case %d: unexpected panic %v", i, recovered)
			}
			value := "-"
			if curve != nil {
				if err != nil || len(util) != 1 || len(util[0]) != 2 {
					t.Fatalf("case %d: unexpected cached curve result", i)
				}
				if old, ok := curves[r.Flags]; ok && (old != curve || series[r.Flags] != &util[0][0]) {
					t.Fatalf("case %d: curve or util was recomputed", i)
				}
				curves[r.Flags], series[r.Flags] = curve, &util[0][0]
				value = fmt.Sprintf("s:%d", util[0][0].Time)
			} else if err != nil {
				if util != nil {
					t.Fatalf("case %d: unexpected util on error", i)
				}
				index := -1
				for j, e := range injectedErrors {
					if e == err {
						index = j
						break
					}
				}
				if index < 0 {
					t.Fatalf("case %d unexpected error %v", i, err)
				}
				value = fmt.Sprintf("e:%d", index)
			} else if util != nil {
				t.Fatalf("case %d: util without curve or error", i)
			}
			initialized := len(calls) > before
			if len(calls) > before+1 || initialized && calls[before] != trace.UtilFlags(r.Flags) {
				t.Fatalf("case %d: misdirected initializer calls %v", i, calls[before:])
			}
			rows = append(rows, fmt.Sprintf("%t:%t:%s", initialized, recovered != nil, value))
		}
		if got := strings.Join(rows, "|"); got != tc.Want {
			t.Fatalf("case %d: got %q; want %q", i, got, tc.Want)
		}
	}
}

func checkConcurrentMMUCache(t *testing.T) {
	var calls atomic.Int32
	m := mmu{cache: make(map[trace.UtilFlags]*mmuCacheEntry)}
	m.f = func(trace.UtilFlags) ([][]trace.MutatorUtil, error) {
		calls.Add(1)
		return [][]trace.MutatorUtil{{{Time: 0, Util: 1}, {Time: 10, Util: 1}}}, nil
	}
	var wg sync.WaitGroup
	curves := make([]*trace.MMUCurve, 8)
	start := make(chan struct{})
	for i := range curves {
		wg.Go(func() {
			<-start
			_, curve, err := m.get(trace.UtilSTW)
			if err != nil {
				t.Error(err)
			}
			curves[i] = curve
		})
	}
	close(start)
	wg.Wait()
	if calls.Load() != 1 || curves[0] == nil {
		t.Fatalf("got %d initializer calls and curve %v", calls.Load(), curves[0])
	}
	for _, curve := range curves {
		if curve != curves[0] {
			t.Fatal("concurrent callers received distinct curves")
		}
	}
}
