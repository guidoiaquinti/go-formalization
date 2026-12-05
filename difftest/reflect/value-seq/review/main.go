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

type fixture struct {
	label     string
	value     any
	shape     int
	desc      int
	parameter int
	budget    int
	want      []int
}

func observe(f fixture) error {
	typ := reflect.TypeFor[int]()
	if f.shape < 15 {
		typ = reflect.TypeOf(f.value)
	}
	var got []int
	var wrongType bool
	reflect.ValueOf(f.value).Seq()(func(v reflect.Value) bool {
		if v.Type() != typ || v.CanAddr() || v.CanSet() {
			wrongType = true
			return false
		}
		switch v.Kind() {
		case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
			got = append(got, int(v.Uint()))
		default:
			got = append(got, int(v.Int()))
		}
		return len(got) <= f.budget
	})
	if wrongType || !slices.Equal(got, f.want) {
		return fmt.Errorf("%s: Go yielded %v, wrong type or access=%t; want %v", f.label, got, wrongType, f.want)
	}
	return nil
}

func constructorPanic(v any) (message any) {
	defer func() { message = recover() }()
	_ = reflect.ValueOf(v).Seq()
	return
}

func run() error {
	cases := []fixture{
		{"prior width mutant witness", "é日🙂x", 20, 1, 0, 11, []int{0, 2, 5, 9}},
		{"three and four byte lower boundaries", "\u0800\U00010000x", 20, 1, 0, 11, []int{0, 3, 7}},
		{"three and four byte upper boundaries", "\uffff\U0010ffffx", 20, 1, 0, 11, []int{0, 3, 7}},
		{"stop after three-byte start", "a€🙂x", 20, 1, 0, 1, []int{0, 1}},
		{"stop after four-byte start", "a€🙂x", 20, 1, 0, 2, []int{0, 1, 4}},
		{"malformed mixed with wide runes", "é\xff日🙂x", 20, 1, 0, 11, []int{0, 2, 3, 6, 10}},
		{"incomplete and overlong sequences", "\xe2\x82Z\xf0\x80\x80\x80q", 20, 1, 0, 11, []int{0, 1, 2, 3, 4, 5, 6, 7}},
		{"empty string", "", 20, 1, 0, 0, nil},
		{"named signed integer stays typed", narrow(5), 5, 6, 5, 1, []int{0, 1}},
		{"named unsigned integer stays typed", wide(3), 13, 14, 3, 11, []int{0, 1, 2}},
		{"negative integer", narrow(-1), 5, 6, -1, 1, nil},
		{"nil pointer to array", (*[4]int)(nil), 17, 1, 4, 11, []int{0, 1, 2, 3}},
		{"nil slice", []int(nil), 18, 1, 0, 0, nil},
	}
	var input strings.Builder
	var wants []string
	for _, f := range cases {
		if err := observe(f); err != nil {
			return err
		}
		fmt.Fprintf(&input, "%d %d", f.budget, f.shape)
		if f.shape == 20 {
			for _, b := range []byte(f.value.(string)) {
				fmt.Fprintf(&input, " %d", b)
			}
		} else {
			fmt.Fprintf(&input, " %d", f.parameter)
		}
		input.WriteByte('\n')
		var row []string
		for _, i := range f.want {
			row = append(row, fmt.Sprintf("%d:%d", f.desc, i))
		}
		wants = append(wants, "|"+strings.Join(row, ","))
	}
	const failure = "reflect: bool cannot produce iter.Seq[Value]"
	if got := constructorPanic(false); got != failure {
		return fmt.Errorf("unsupported bool returned panic %v, want %q", got, failure)
	}
	fmt.Fprintln(&input, "0 21")
	wants = append(wants, "!"+failure)

	for i, got := range check.LeanRows("godiff-reflect-value-seq", len(wants), strings.NewReader(input.String())) {
		if got != wants[i] {
			return fmt.Errorf("review row %d: Lean %q, want %q", i, got, wants[i])
		}
	}
	fmt.Printf("Go and Lean passed %d independent sequence witnesses.\n", len(wants))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
