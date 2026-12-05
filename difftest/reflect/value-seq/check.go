package main

import (
	"fmt"
	"log"
	"reflect"
	"slices"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type narrow int8
type wide uint64
type count int
type usize uintptr

func integers(n int) []any {
	return []any{
		n, int8(n), int16(n), int32(n), int64(n), narrow(n), count(n),
		uint(n), uint8(n), uint16(n), uint32(n), uint64(n), uintptr(n), wide(n), usize(n),
	}
}

func eagerError(v reflect.Value) (out string) {
	defer func() {
		if caught := recover(); caught != nil {
			out = "!" + fmt.Sprint(caught)
		}
	}()
	_ = v.Seq()
	return "returned"
}

func indexes(n int) []int {
	var result []int
	for i := range n {
		result = append(result, i)
	}
	return result
}

func observe(input any, typ reflect.Type, descriptor, budget int, want []int) (string, error) {
	var observed []int
	var rendered []string
	var typeErr error
	iterate := reflect.ValueOf(input).Seq()
	iterate(func(v reflect.Value) bool {
		if v.Type() != typ || v.CanAddr() || v.CanSet() {
			typeErr = fmt.Errorf("yielded type %v and access %t/%t, want %v and no access",
				v.Type(), v.CanAddr(), v.CanSet(), typ)
			return false
		}
		var number int
		if v.Kind() >= reflect.Uint && v.Kind() <= reflect.Uintptr {
			number = int(v.Uint())
		} else {
			number = int(v.Int())
		}
		observed = append(observed, number)
		rendered = append(rendered, fmt.Sprintf("%d:%d", descriptor, number))
		return len(observed) <= budget
	})
	if typeErr != nil {
		return "", typeErr
	}
	if want = want[:min(len(want), budget+1)]; !slices.Equal(observed, want) {
		return "", fmt.Errorf("budget %d, received indexes %v, want %v", budget, observed, want)
	}
	return "|" + strings.Join(rendered, ","), nil
}

func run() error {
	var input strings.Builder
	var rows []string
	add := func(budget, shape, descriptor int, value any, typ reflect.Type, want []int, args ...int) error {
		got, err := observe(value, typ, descriptor, budget, want)
		if err != nil {
			return fmt.Errorf("shape %d args %v: %w", shape, args, err)
		}
		fmt.Fprintf(&input, "%d %d", budget, shape)
		for _, x := range args {
			fmt.Fprintf(&input, " %d", x)
		}
		input.WriteByte('\n')
		rows = append(rows, got)
		return nil
	}
	texts := []string{"", "A", "Aé\xffB", "é日🙂x", "\x00A", "\xc0\xaf!", "\xe2\x82", "\xed\xa0\x80", "\xf4\x90\x80\x80", "\x80\xbfÇ", "a\xe2b\x81", "€🙂A", "\xe0\xa0\x80\xf0\x90\x80\x80!", "\x01\xef\xbf\xbf\xf4\x8f\xbf\xbf?"}
	for budget := range 12 {
		for n := -2; n <= 8; n++ {
			for shape, number := range integers(n) {
				if n < 0 && shape >= 7 {
					continue
				}
				if err := add(budget, shape, shape+1, number, reflect.TypeOf(number), indexes(n), n); err != nil {
					return err
				}
			}
		}
		for i, fixture := range []struct {
			value  any
			length int
		}{
			{[3]int{9, 8, 7}, 3}, {[]string{"x", "y"}, 2}, {(*[4]int)(nil), 4},
			{[]int(nil), 0}, {&[2]int{5, 6}, 2},
		} {
			if err := add(budget, i+15, 1, fixture.value, reflect.TypeFor[int](), indexes(fixture.length), fixture.length); err != nil {
				return err
			}
		}
		for _, text := range texts {
			var want []int
			for i := range text {
				want = append(want, i)
			}
			args := make([]int, len(text))
			for i := range len(text) {
				args[i] = int(text[i])
			}
			if err := add(budget, 20, 1, text, reflect.TypeFor[int](), want, args...); err != nil {
				return err
			}
		}
	}
	for i, value := range []any{true, (*int)(nil), func() int { return 1 }} {
		got := eagerError(reflect.ValueOf(value))
		want := fmt.Sprintf("!reflect: %v cannot produce iter.Seq[Value]", reflect.TypeOf(value))
		if got != want {
			return fmt.Errorf("eager unsupported-kind result %q, want %q", got, want)
		}
		fmt.Fprintf(&input, "0 %d\n", i+21)
		rows = append(rows, got)
	}
	for i, got := range check.LeanRows("godiff-reflect-value-seq", len(rows), strings.NewReader(input.String())) {
		if got != rows[i] {
			return fmt.Errorf("case %d: Lean returned %q, want %q", i, got, rows[i])
		}
	}
	fmt.Printf("Go and Lean agree on %d reflect.Value.Seq fixtures.\n", len(rows))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
