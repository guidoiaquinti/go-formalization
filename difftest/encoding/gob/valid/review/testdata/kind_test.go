package gob

import (
	"reflect"
	"testing"
)

func TestGoLeanReviewGobValid(t *testing.T) {
	var (
		p *int
		i any
	)
	for _, c := range []struct {
		name  string
		value reflect.Value
		want  bool
	}{
		{"missing map key", reflect.ValueOf(map[int]int{}).MapIndex(reflect.ValueOf(1)), false},
		{"nil pointer", reflect.ValueOf(p), false},
		{"pointer to nil pointer", reflect.ValueOf(&p), true},
		{"nil interface", reflect.ValueOf(&i).Elem(), true},
		{"nil channel", reflect.ValueOf((chan int)(nil)), true},
		{"nil function", reflect.ValueOf((func())(nil)), true},
		{"nil map", reflect.ValueOf((map[int]int)(nil)), true},
		{"nil slice", reflect.ValueOf(([]int)(nil)), true},
		{"zero integer", reflect.ValueOf(0), true},
	} {
		if got := valid(c.value); got != c.want {
			t.Errorf("%s: valid = %t, want %t", c.name, got, c.want)
		}
	}
}
