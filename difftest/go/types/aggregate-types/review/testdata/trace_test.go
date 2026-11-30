package types

import (
	"slices"
	"testing"
)

func TestGoLeanAggregateReview(t *testing.T) {
	a := NewField(0, nil, "A", Typ[Int], false)
	b := NewField(0, nil, "B", Typ[String], false)
	c := NewField(0, nil, "C", Typ[Int], false)
	fields := []*Var{a, b}
	tags := []string{"old", "\xff\x00"}
	s, tu := NewStruct(fields, tags), NewTuple(fields...)
	seq, vars := s.Fields(), tu.Variables()
	fields[0], tags[0] = c, "new"
	if s.Field(0) != c || tu.At(0) != c || s.Tag(0) != "new" || s.Tag(1) != "\xff\x00" {
		t.Fatal("constructor did not retain backing")
	}
	for _, iterator := range []func(func(*Var) bool){seq, vars} {
		var first []*Var
		iterator(func(v *Var) bool { first = append(first, v); return false })
		if !slices.Equal(first, []*Var{c}) {
			t.Fatal("iterator did not stop after first false")
		}
		var all []*Var
		iterator(func(v *Var) bool { all = append(all, v); return true })
		if !slices.Equal(all, []*Var{c, b}) {
			t.Fatal("second iterator invocation did not restart")
		}
	}
	var nilStruct *Struct
	var nilTuple *Tuple
	if nilStruct.Underlying() == nil || nilTuple.Underlying() == nil || nilTuple.Len() != 0 {
		t.Fatal("typed nil or nil length behavior changed")
	}
	nilTuple.Variables()(func(*Var) bool { t.Fatal("nil tuple yielded"); return false })
}
