package main

import (
	"fmt"
	"log"
	"reflect"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type Key int
type Element int
type Box struct{ Value Element }

func actual(t reflect.Type) (element reflect.Type, panicText string) {
	defer func() {
		if caught := recover(); caught != nil {
			panicText = "!" + fmt.Sprint(caught)
		}
	}()
	return t.Elem(), ""
}

func main() {
	witnesses := []struct {
		receiver reflect.Type
		element  reflect.Type
		wire     string
		want     string
	}{
		{reflect.TypeFor[map[Key]Element](), reflect.TypeFor[Element](), "21 31 7", "31"},
		{reflect.TypeFor[map[Element]Key](), reflect.TypeFor[Key](), "21 7 31", "7"},
		{reflect.TypeFor[[0]Element](), reflect.TypeFor[Element](), "17 31 0", "31"},
		{reflect.TypeFor[chan<- <-chan Element](), reflect.TypeFor[<-chan Element](), "18 11 0", "11"},
		{reflect.TypeFor[**Element](), reflect.TypeFor[*Element](), "22 13 0", "13"},
		{reflect.TypeFor[[]Box](), reflect.TypeFor[Box](), "23 17 0", "17"},
		{reflect.TypeFor[Box](), nil, "25 17 31 109 97 105 110 46 66 111 120", "!reflect: Elem of invalid type main.Box"},
	}
	var input strings.Builder
	for _, w := range witnesses {
		element, panicText := actual(w.receiver)
		wantPanic := ""
		if w.element == nil {
			wantPanic = w.want
		}
		if element != w.element || panicText != wantPanic {
			log.Fatalf("Go Elem(%v) = %v, %q, want %v, %q", w.receiver, element, panicText, w.element, wantPanic)
		}
		fmt.Fprintln(&input, w.wire)
	}
	for i, got := range check.LeanRows("godiff-reflect-type-elem", len(witnesses), strings.NewReader(input.String())) {
		w := witnesses[i]
		if got != w.want {
			log.Fatalf("Lean Elem(%v) = %q, want %q", w.receiver, got, w.want)
		}
	}
	fmt.Printf("Go and Lean passed %d element identity controls.\n", len(witnesses))
}
