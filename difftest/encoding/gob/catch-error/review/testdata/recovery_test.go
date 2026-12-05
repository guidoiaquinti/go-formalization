package gob

import (
	"errors"
	"runtime"
	"testing"
)

type leanReviewCatchMap map[string]int
type leanReviewCatchPointer struct{}

func (leanReviewCatchMap) Error() string      { panic("error text unexpectedly requested") }
func (*leanReviewCatchPointer) Error() string { panic("error text unexpectedly requested") }

func TestGoLeanCatchErrorReview(t *testing.T) {
	run := func(slot *error, action func()) (recovered any) {
		defer func() { recovered = recover() }()
		func() {
			defer catchError(slot)
			action()
		}()
		return nil
	}
	initial := errors.New("same text")
	var slot error = initial
	if got := run(&slot, func() {}); got != nil || slot != initial {
		t.Fatal("no panic failed to preserve the destination")
	}
	if got := run(nil, func() {}); got != nil {
		t.Fatal("no panic unexpectedly dereferenced a nil destination")
	}
	if got := run(&slot, func() { error_(nil) }); got != nil || slot != nil {
		t.Fatal("wrapped nil did not clear the destination")
	}
	typedNil := (*leanReviewCatchPointer)(nil)
	if got := run(&slot, func() { error_(typedNil) }); got != nil || slot != typedNil {
		t.Fatal("wrapped typed nil did not preserve dynamic type")
	}
	payload := leanReviewCatchMap{"initial": 2}
	if got := run(&slot, func() { error_(payload) }); got != nil {
		t.Fatal("wrapped noncomparable error was not recovered")
	}
	if got, ok := slot.(leanReviewCatchMap); !ok || got["initial"] != 2 {
		t.Fatal("wrapped noncomparable error did not arrive in destination")
	} else {
		got["new"] = 4
		if payload["new"] != 4 {
			t.Fatal("wrapped map payload was copied")
		}
	}
	slot = initial
	foreign := &gobError{errors.New("same text")}
	if got := run(&slot, func() { panic(foreign) }); got != foreign || slot != initial {
		t.Fatal("foreign wrapper pointer was swallowed, replaced, or written into destination")
	}
	if got := run(nil, func() { panic(foreign) }); got != foreign {
		t.Fatal("foreign wrapper pointer did not take priority over a nil destination")
	}
	if got := run(nil, func() { error_(nil) }); got == nil {
		t.Fatal("wrapped nil failed to trigger the nil-destination panic")
	} else if _, ok := got.(runtime.Error); !ok {
		t.Fatalf("nil-destination panic type = %T, want runtime.Error", got)
	}
	t.Log("eight independent deferred recovery and payload cases passed")
}
