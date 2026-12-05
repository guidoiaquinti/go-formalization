package main

import (
	"fmt"
	"log"
	"reflect"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type receive <-chan int
type send chan<- int
type both chan int
type 名前 string
type 送信 chan<- 名前

func observe(t reflect.Type) (out string) {
	defer func() {
		if caught := recover(); caught != nil {
			out = "!" + fmt.Sprint(caught)
		}
	}()
	return strconv.Itoa(int(t.ChanDir()))
}

func run() error {
	var input strings.Builder
	var rows []string
	addChannel := func(typ reflect.Type, direction int) error {
		got, want := observe(typ), strconv.Itoa(direction)
		if got != want {
			return fmt.Errorf("ChanDir(%v): got %q, want %q", typ, got, want)
		}
		fmt.Fprintln(&input, direction)
		rows = append(rows, got)
		return nil
	}
	for _, fixture := range []struct {
		typ       reflect.Type
		direction int
	}{
		{reflect.TypeFor[<-chan bool](), 1}, {reflect.TypeFor[chan<- bool](), 2}, {reflect.TypeFor[chan bool](), 3},
		{reflect.TypeFor[receive](), 1}, {reflect.TypeFor[send](), 2}, {reflect.TypeFor[both](), 3},
		{reflect.TypeFor[送信](), 2}, {reflect.TypeFor[chan<- <-chan int](), 2},
		{reflect.TypeFor[<-chan chan<- int](), 1},
	} {
		if err := addChannel(fixture.typ, fixture.direction); err != nil {
			return err
		}
	}
	for _, element := range []reflect.Type{
		reflect.TypeFor[struct{}](), reflect.TypeFor[[4096]byte](), reflect.TypeFor[int](),
		reflect.TypeFor[名前](), reflect.TypeFor[any](), reflect.TypeFor[func(int) bool](),
		reflect.TypeFor[map[int]string](), reflect.TypeFor[[]byte](), reflect.TypeFor[receive](),
		reflect.TypeFor[chan<- <-chan int](),
	} {
		for _, fixture := range []struct {
			direction reflect.ChanDir
			code      int
		}{
			{reflect.RecvDir, 1}, {reflect.SendDir, 2}, {reflect.BothDir, 3},
		} {
			if err := addChannel(reflect.ChanOf(fixture.direction, element), fixture.code); err != nil {
				return err
			}
		}
	}
	for _, typ := range []reflect.Type{
		reflect.TypeFor[bool](), reflect.TypeFor[int](), reflect.TypeFor[complex128](),
		reflect.TypeFor[名前](), reflect.TypeFor[struct{ Queue chan int }](),
		reflect.TypeFor[any](), reflect.TypeFor[interface{ String() string }](),
		reflect.TypeFor[func() chan int](), reflect.TypeFor[[2]receive](),
		reflect.TypeFor[[]send](), reflect.TypeFor[map[int]both](), reflect.TypeFor[*both](),
	} {
		got, want := observe(typ), "!reflect: ChanDir of non-chan type "+typ.String()
		if got != want {
			return fmt.Errorf("ChanDir(%v): got %q, want %q", typ, got, want)
		}
		input.WriteByte('0')
		for _, point := range typ.String() {
			fmt.Fprintf(&input, " %d", point)
		}
		input.WriteByte('\n')
		rows = append(rows, got)
	}
	for i, got := range check.LeanRows("godiff-reflect-type-chan-dir", len(rows), strings.NewReader(input.String())) {
		if got != rows[i] {
			return fmt.Errorf("case %d: Lean returned %q, want %q", i, got, rows[i])
		}
	}
	fmt.Printf("Go and Lean agree on %d reflect.rtype.ChanDir profiles.\n", len(rows))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
