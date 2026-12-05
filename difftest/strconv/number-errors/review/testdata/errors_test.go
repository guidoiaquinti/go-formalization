package strconv_test

import (
	"strconv"
	"strings"
	"testing"
	"unsafe"
)

type reviewNumberError func() string

func (e reviewNumberError) Error() string { return e() }

type reviewWrappedSentinel struct{ error }

func (e *reviewWrappedSentinel) Unwrap() error { return e.error }

func TestGoLeanReviewNumberErrors(t *testing.T) {
	const fn = "F\x00"
	input := strings.Clone("\xff\"\n")
	t.Run("Error", func(t *testing.T) {
		calls := 0
		err := &strconv.NumError{Func: fn, Num: input, Err: reviewNumberError(func() string {
			calls++
			return "cause\x00\xff"
		})}
		const want = "strconv.F\x00: parsing \"\\xff\\\"\\n\": cause\x00\xff"
		if got := err.Error(); got != want || calls != 1 {
			t.Fatalf("Error = %q in %d calls, want %q in 1 call", got, calls, want)
		}
		token := new(int)
		err.Err = reviewNumberError(func() string {
			calls++
			panic(token)
		})
		defer func() {
			if got := recover(); got != token || calls != 2 {
				t.Errorf("panic = %T %v in %d total calls, want original token in 2 total calls", got, got, calls)
			}
		}()
		_ = err.Error()
	})
	t.Run("constructors and conversion", func(t *testing.T) {
		external := &reviewWrappedSentinel{strconv.ErrSyntax}
		first, mapped := strconv.GoLeanNumberErrors(fn, input, -37, 65, external)
		second, _ := strconv.GoLeanNumberErrors(fn, input, -37, 65, external)
		want := []string{"invalid syntax", "value out of range", "invalid base -37", "invalid bit size 65"}
		for i, direct := range first {
			converted, ok := mapped[i].(*strconv.NumError)
			if !ok {
				t.Fatalf("conversion %d returned %T, want *NumError", i, mapped[i])
			}
			for _, got := range []*strconv.NumError{direct, second[i], converted} {
				if got.Func != fn || got.Num != input || got.Err.Error() != want[i] {
					t.Fatalf("case %d returned %#v, want function %q, input %q, cause %q", i, got, fn, input, want[i])
				}
				if unsafe.StringData(got.Num) == unsafe.StringData(input) {
					t.Fatalf("case %d retained the input storage", i)
				}
				if (i == 0 && got.Err != strconv.ErrSyntax) || (i == 1 && got.Err != strconv.ErrRange) {
					t.Fatalf("case %d lost public sentinel identity", i)
				}
			}
			if direct == second[i] || direct == converted || second[i] == converted {
				t.Fatalf("case %d reused a NumError object", i)
			}
		}
		if mapped[4] != nil || mapped[5] != external || mapped[6] != strconv.ErrSyntax {
			t.Fatalf("non-internal sentinels were changed: %v", mapped[4:])
		}
		var nilExternal *reviewWrappedSentinel
		_, typedNil := strconv.GoLeanNumberErrors(fn, input, -37, 65, nilExternal)
		if typedNil[5] != error(nilExternal) {
			t.Fatal("typed nil error interface was changed")
		}
		called := 0
		_, opaque := strconv.GoLeanNumberErrors(fn, input, -37, 65, reviewNumberError(func() string {
			called++
			return "opaque"
		}))
		got, ok := opaque[5].(reviewNumberError)
		if !ok || called != 0 || got.Error() != "opaque" || called != 1 {
			t.Fatalf("noncomparable error changed or invoked during conversion: %T, calls %d", opaque[5], called)
		}
	})
}
