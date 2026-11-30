package big

import (
	"reflect"
	"testing"
)

func TestGoLeanNatRemReview(t *testing.T) {
	type result struct {
		remainder                string
		panicValue               any
		mark                     int
		live, dividend, separate bool
	}
	type operation func(nat, *stack, nat, nat) nat
	observe := func(op operation, u, v nat, pending int) (got result) {
		stk := getStack()
		defer stk.free()
		stk.restore(0)
		live := stk.nat(pending)
		for i := range live {
			live[i] = Word(i + 71)
		}
		mark := stk.save()
		prior := append(nat(nil), u...)
		defer func() {
			got.panicValue = recover()
			got.mark = stk.save()
			got.dividend = reflect.DeepEqual(u, prior)
			got.live = true
			for i, word := range live {
				got.live = got.live && word == Word(i+71)
			}
			if mark != 8 && mark != 12 {
				t.Fatalf("unexpected starting mark %d", mark)
			}
		}()
		r := op(u, stk, u, v)
		got.remainder = (&Int{abs: r}).String()
		got.separate = !alias(r, u)
		return
	}
	quotient := func(z nat, stk *stack, u, v nat) nat {
		defer stk.restore(stk.save())
		q := stk.nat(max(1, len(u)-(len(v)-1)))
		out, _ := q.div(stk, nil, u, v)
		return out
	}
	noRestore := func(z nat, stk *stack, u, v nat) nat {
		q := stk.nat(max(1, len(u)-(len(v)-1)))
		_, r := q.div(stk, nil, u, v)
		return r
	}
	forgetAlias := func(z nat, stk *stack, u, v nat) nat {
		defer stk.restore(stk.save())
		q := stk.nat(max(1, len(u)-(len(v)-1)))
		_, r := q.div(stk, z, u, v)
		return r
	}
	skipZeroPanic := func(z nat, stk *stack, u, v nat) nat {
		if len(v) == 0 {
			return nil
		}
		return z.rem(stk, u, v)
	}
	single := func() {
		want := result{"2", nil, 8, true, true, true}
		if got := observe(nat.rem, nat{100}, nat{7}, 5); got != want {
			t.Fatalf("live aliased remainder: got %+v, want %+v", got, want)
		}
		if got := observe(quotient, nat{100}, nat{7}, 5); got.remainder == want.remainder {
			t.Fatal("quotient mutation survived")
		}
		if got := observe(forgetAlias, nat{100}, nat{7}, 5); got.dividend || got.separate {
			t.Fatalf("alias mutation survived: %+v", got)
		}
	}
	single()
	wantPanic := result{"", "division by zero", 8, true, true, false}
	if got := observe(nat.rem, nat{100}, nil, 5); got != wantPanic {
		t.Fatalf("zero divisor: got %+v, want %+v", got, wantPanic)
	}
	if got := observe(noRestore, nat{100}, nil, 5); got.mark == wantPanic.mark {
		t.Fatal("stack restoration mutation survived panic")
	}
	if got := observe(skipZeroPanic, nat{100}, nil, 5); got.panicValue == wantPanic.panicValue {
		t.Fatal("zero divisor mutation survived")
	}
	wantLarge := result{"1", nil, 12, true, true, true}
	if got := observe(nat.rem, nat{1, 1}, nat{0, 1}, 9); got != wantLarge {
		t.Fatalf("two-word remainder: got %+v, want %+v", got, wantLarge)
	}
	if got := observe(noRestore, nat{1, 1}, nat{0, 1}, 9); got.mark == wantLarge.mark {
		t.Fatal("stack restoration mutation survived return")
	}
	t.Log("three fixed receipts rejected five executable mutation observations")
}
