package gob

import "testing"

type leanReviewMapError map[string]int
type leanReviewFuncError func() int
type leanReviewPointerError struct{ id int }

func (leanReviewMapError) Error() string      { panic("Error method unexpectedly called") }
func (leanReviewFuncError) Error() string     { panic("Error method unexpectedly called") }
func (*leanReviewPointerError) Error() string { panic("Error method unexpectedly called") }

func TestGoLeanErrorWrapperReview(t *testing.T) {
	wrapped := func(input error) (err error) {
		t.Helper()
		value := func() (value any) {
			defer func() { value = recover() }()
			error_(input)
			return nil
		}()
		out, ok := value.(gobError)
		if !ok {
			t.Fatalf("recovered %T, want concrete gobError", value)
		}
		return out.err
	}
	if got := wrapped(nil); got != nil {
		t.Fatalf("wrapped untyped nil acquired dynamic type %T", got)
	}
	var ptr *leanReviewPointerError
	if got, ok := wrapped(ptr).(*leanReviewPointerError); !ok || got != nil {
		t.Fatal("typed nil pointer or its dynamic type was lost")
	}
	ref := &leanReviewPointerError{id: 7}
	if got, ok := wrapped(ref).(*leanReviewPointerError); !ok || got != ref {
		t.Fatal("non-nil pointer was replaced")
	}
	var empty leanReviewMapError
	if got, ok := wrapped(empty).(leanReviewMapError); !ok || got != nil {
		t.Fatal("typed nil map or its dynamic type was lost")
	}
	m := leanReviewMapError{"original": 17}
	if got, ok := wrapped(m).(leanReviewMapError); !ok || got["original"] != 17 {
		t.Fatal("map contents or its dynamic type changed")
	} else {
		got["new"] = 29
		if m["new"] != 29 {
			t.Fatal("backing map identity was lost")
		}
	}
	var nilFunc leanReviewFuncError
	if got, ok := wrapped(nilFunc).(leanReviewFuncError); !ok || got != nil {
		t.Fatal("typed nil function or its dynamic type was lost")
	}
	value := 18
	fn := leanReviewFuncError(func() int { return value })
	if got, ok := wrapped(fn).(leanReviewFuncError); !ok || got() != 18 {
		t.Fatal("closure or its dynamic type changed")
	} else {
		value = 31
		if got() != 31 {
			t.Fatal("closure capture identity was lost")
		}
	}
	t.Log("seven independent panic-wrapper and payload cases passed")
}
