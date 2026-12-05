package main

import (
	"fmt"
	"iter"
	"log"
	"reflect"
	"slices"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type element int
type name string

type fixture struct {
	source   reflect.Value
	values   []element
	writable bool
	sequence string
	text     bool
}

func indexedFixture(shape, n int) fixture {
	backing := &[3]element{element(n), element(n + 1), element(2 * n)}
	switch shape {
	case 0:
		return fixture{source: reflect.ValueOf(*backing), values: backing[:]}
	case 1:
		return fixture{source: reflect.ValueOf(backing).Elem(), values: backing[:], writable: true}
	case 2:
		return fixture{source: reflect.ValueOf(backing[:]), values: backing[:], writable: true}
	case 3:
		return fixture{source: reflect.ValueOf([]element(nil)), writable: true}
	case 4:
		return fixture{source: reflect.ValueOf(backing), values: backing[:], writable: true}
	case 5:
		return fixture{source: reflect.ValueOf(&[0]element{}), writable: true}
	case 6:
		return fixture{source: reflect.ValueOf((*[3]element)(nil))}
	case 7:
		return fixture{source: reflect.ValueOf(n)}
	default:
		panic("unknown indexed fixture")
	}
}

func create(source reflect.Value) (iterator iter.Seq2[reflect.Value, reflect.Value], panicText string) {
	defer func() {
		if caught := recover(); caught != nil {
			panicText = fmt.Sprint(caught)
		}
	}()
	return source.Seq2(), ""
}

func collect(iterator iter.Seq2[reflect.Value, reflect.Value], f fixture, budget int) (events []string, panicText string, err error) {
	defer func() {
		if caught := recover(); caught != nil {
			panicText = fmt.Sprint(caught)
		}
	}()
	iterator(func(key, value reflect.Value) bool {
		valueType := reflect.TypeFor[element]()
		if f.text {
			valueType = reflect.TypeFor[rune]()
		}
		if key.Type() != reflect.TypeFor[int]() || key.CanAddr() || key.CanSet() ||
			value.Type() != valueType || value.CanAddr() != f.writable || value.CanSet() != f.writable {
			err = fmt.Errorf("incorrect yielded descriptors or access")
			return false
		}
		index := int(key.Int())
		if f.writable && (index < 0 || index >= len(f.values) || value.Addr().Interface().(*element) != &f.values[index]) {
			err = fmt.Errorf("yielded value does not alias source element at %d", index)
			return false
		}
		alias := "-"
		if f.writable {
			alias = strconv.Itoa(index)
		}
		events = append(events, fmt.Sprintf("%d:%d:%t:%t:%s", index, value.Int(), f.text, value.CanAddr(), alias))
		return len(events) <= budget
	})
	return events, "", err
}

func observe(shape, budget int, f fixture) (string, error) {
	iterator, panicText := create(f.source)
	if shape == 6 || shape == 7 {
		want := fmt.Sprintf("reflect: %v cannot produce iter.Seq2[Value, Value]", f.source.Type())
		if panicText != want {
			return "", fmt.Errorf("eager panic %q, want %q", panicText, want)
		}
		return "eager!" + panicText, nil
	}
	if panicText != "" {
		return "", fmt.Errorf("unexpected eager panic %q", panicText)
	}
	var want []string
	if f.text {
		for index, runeValue := range f.sequence {
			want = append(want, fmt.Sprintf("%d:%d:true:false:-", index, runeValue))
		}
	} else {
		for index, value := range f.values {
			alias := "-"
			if f.writable {
				alias = strconv.Itoa(index)
			}
			want = append(want, fmt.Sprintf("%d:%d:false:%t:%s", index, value, f.writable, alias))
		}
	}
	want = want[:min(len(want), budget+1)]
	var rendered []string
	for repeat := range 2 {
		events, panicText, err := collect(iterator, f, budget)
		if err != nil {
			return "", err
		}
		if (shape == 4 || shape == 5) && repeat == 1 {
			if panicText != "reflect: call of reflect.Value.Elem on array Value" || len(events) != 0 {
				return "", fmt.Errorf("restarting pointer iterator yielded %v with panic %q", events, panicText)
			}
			rendered = append(rendered, "!"+panicText)
		} else {
			if panicText != "" || !slices.Equal(events, want) {
				return "", fmt.Errorf("traversal %d returned %v with panic %q, want %v", repeat, events, panicText, want)
			}
			rendered = append(rendered, strings.Join(events, ","))
		}
	}
	return "|" + strings.Join(rendered, "|"), nil
}

func run() error {
	var input strings.Builder
	var rows []string
	add := func(shape, budget int, f fixture, data ...int) error {
		got, err := observe(shape, budget, f)
		if err != nil {
			return fmt.Errorf("shape=%d budget=%d data=%v: %w", shape, budget, data, err)
		}
		fmt.Fprintf(&input, "%d %d", shape, budget)
		for _, x := range data {
			fmt.Fprintf(&input, " %d", x)
		}
		input.WriteByte('\n')
		rows = append(rows, got)
		return nil
	}
	for budget := range 10 {
		for shape := range 8 {
			for _, n := range []int{-2, 0, 3} {
				if err := add(shape, budget, indexedFixture(shape, n), n); err != nil {
					return err
				}
			}
		}
		for _, text := range []string{"", "a", "é日🙂x", "€🙂A", "\xe0\xa0\x80", "\xf4\x8f\xbf\xbf!", "\xc0\xaf!", "\xe2\x82", "\xed\xa0\x80", "A\x00\xffz"} {
			raw := make([]int, len(text))
			for i := range len(text) {
				raw[i] = int(text[i])
			}
			for shape, source := range []any{text, name(text)} {
				if err := add(shape+8, budget, fixture{source: reflect.ValueOf(source), sequence: text, text: true}, raw...); err != nil {
					return err
				}
			}
		}
	}
	for i, got := range check.LeanRows("godiff-reflect-value-seq2", len(rows), strings.NewReader(input.String())) {
		if got != rows[i] {
			return fmt.Errorf("case %d: Lean returned %q, want %q", i, got, rows[i])
		}
	}
	fmt.Printf("Go and Lean agree on %d reflect.Value.Seq2 profiles.\n", len(rows))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
