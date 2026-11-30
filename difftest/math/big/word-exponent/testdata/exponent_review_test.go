package big

import (
	"runtime"
	"testing"
)

func TestGoLeanWordExponentReview(t *testing.T) {
	assertScratch := func(name string, call func(*stack), panicExpected any) {
		t.Helper()
		stk := getStack()
		defer stk.free()
		live := stk.nat(5)
		for i := range live {
			live[i] = Word(i + 73)
		}
		mark := stk.save()
		got := func() (failure any) {
			defer func() { failure = recover() }()
			call(stk)
			return nil
		}()
		if panicExpected == "index" {
			if _, ok := got.(runtime.Error); !ok {
				t.Fatalf("%s: expected bounds panic, got %v", name, got)
			}
		} else if got != panicExpected {
			t.Fatalf("%s: panic %v, want %v", name, got, panicExpected)
		}
		if stk.save() != mark {
			t.Fatalf("%s: saved mark %d, want %d", name, stk.save(), mark)
		}
		for i, w := range live {
			if w != Word(i+73) {
				t.Fatalf("%s: scratch prefix overwritten at %d", name, i)
			}
		}
	}
	assertScratch("ordinary long power", func(stk *stack) { nat{0}.expWW(stk, ^Word(0), 7) }, nil)
	assertScratch("real window computation", func(stk *stack) { nat{0}.expNNWindowed(stk, nat{3}, nat{5, 1, 1}, 131) }, nil)
	assertScratch("short exponent before reading empty base", func(stk *stack) { nat{0}.expNNWindowed(stk, nil, nat{1}, 67) }, "big: misuse of expNNWindowed")
	assertScratch("empty base", func(stk *stack) { nat{0}.expNNWindowed(stk, nil, nat{1, 1}, 1) }, "index")
}
