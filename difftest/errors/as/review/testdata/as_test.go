package errors_test

import (
	"errors"
	"testing"
)

type result struct{ tag int }

func (*result) Error() string { return "result" }
func (*result) As(any) bool   { panic("assignment must take precedence") }

type delegate func(any) bool

func (delegate) Error() string     { return "delegate" }
func (f delegate) As(dst any) bool { return f(dst) }

func TestGoLeanAsReview(t *testing.T) {
	if errors.As(nil, nil) {
		t.Fatal("As must return false for nil input before validating the destination")
	}
	if got, ok := errors.AsType[*result](nil); ok || got != nil {
		t.Fatal("AsType must return the zero result for nil input")
	}
	func() {
		defer func() {
			if got := recover(); got != "errors: target cannot be nil" {
				t.Fatalf("As with nil target panicked with %v", got)
			}
		}()
		errors.As(delegate(func(any) bool { panic("delegate ran before validation") }), nil)
	}()

	wanted := &result{tag: 1}
	for _, run := range []func(error, any) bool{errors.As, errors.GoLeanReviewAsSearch} {
		var got *result
		if !run(wanted, &got) || got != wanted {
			t.Fatal("direct assignment must return the original pointer without delegation")
		}
	}
	var slot **result
	if got, ok := errors.GoLeanReviewAsTypeSearch(wanted, &slot); !ok || got != wanted || slot != nil {
		t.Fatal("private generic direct match must leave lazy scratch nil")
	}

	var captured **result
	first := delegate(func(dst any) bool {
		captured = dst.(**result)
		*captured = wanted
		return false
	})
	second := delegate(func(dst any) bool {
		if dst != captured {
			t.Fatal("recursive search changed the target cell")
		}
		return true
	})
	root := errors.Join(errors.Join(first), second, delegate(func(any) bool {
		panic("search must terminate after a match")
	}))
	for _, run := range []func(error, any) bool{errors.As, errors.GoLeanReviewAsSearch} {
		var got *result
		if !run(root, &got) || got != wanted {
			t.Fatal("search must keep a false delegate’s write for the next delegate")
		}
	}
	if got, ok := errors.AsType[*result](root); !ok || got != wanted {
		t.Fatal("public generic search must share its scratch through recursion")
	}
	if got, ok := errors.GoLeanReviewAsTypeSearch(root, &slot); !ok || got != wanted || slot == nil || *slot != wanted {
		t.Fatal("private generic search must expose the same scratch after recursion")
	}

	if got, ok := errors.AsType[*result](first); ok || got != nil {
		t.Fatal("an unsuccessful public generic search must return zero despite a scratch write")
	}
}
