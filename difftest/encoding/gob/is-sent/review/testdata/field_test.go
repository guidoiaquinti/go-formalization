package gob

import (
	"reflect"
	"runtime"
	"testing"
)

type leanReviewChanPointer *<-chan int
type leanReviewFuncPointer **func()

func TestGoLeanIsSentReview(t *testing.T) {
	observe := func(field *reflect.StructField) (sent, panicked bool) {
		defer func() {
			if failure := recover(); failure != nil {
				if _, ok := failure.(runtime.Error); !ok {
					panic(failure)
				}
				panicked = true
			}
		}()
		return isSent(field), false
	}
	cases := []struct {
		field    *reflect.StructField
		want     bool
		panicked bool
	}{
		{nil, false, true},
		{&reflect.StructField{Name: "É"}, false, true},
		{&reflect.StructField{Name: "éZ"}, false, false},
		{&reflect.StructField{Name: "\xc3Z"}, false, false},
		{&reflect.StructField{Name: "\u01c5Z"}, false, false},
		{&reflect.StructField{Name: "É", Type: reflect.TypeFor[***int]()}, true, false},
		{&reflect.StructField{Name: "X", Type: reflect.TypeFor[leanReviewChanPointer]()}, false, false},
		{&reflect.StructField{Name: "X", Type: reflect.TypeFor[*leanReviewFuncPointer]()}, false, false},
		{&reflect.StructField{Name: "X", Type: reflect.TypeFor[*[]func()]()}, true, false},
		{&reflect.StructField{Name: "X", Type: reflect.TypeFor[*map[string]chan int]()}, true, false},
		{&reflect.StructField{Name: "X", Type: reflect.TypeFor[**interface{ M() }]()}, true, false},
	}
	for i, c := range cases {
		if got, panicked := observe(c.field); got != c.want || panicked != c.panicked {
			t.Fatalf("case %d: isSent = (%t, %t), want (%t, %t)", i, got, panicked, c.want, c.panicked)
		}
	}
	t.Logf("%d independent field name, terminal-kind, and panic expectations passed", len(cases))
}
