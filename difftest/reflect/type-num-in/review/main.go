package main

import (
	"fmt"
	"log"
	"reflect"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type Receiver int

func (Receiver) Method(_ ...int) bool { return false }

func actual(t reflect.Type) (out string) {
	defer func() {
		if caught := recover(); caught != nil {
			out = "!" + fmt.Sprint(caught)
		}
	}()
	return strconv.Itoa(t.NumIn())
}

func main() {
	witnesses := []struct {
		typ  reflect.Type
		wire string
		want string
	}{
		{reflect.TypeFor[func([]int)](), "1 1 0 0", "1"},
		{reflect.TypeFor[func([]int) (int, bool)](), "1 1 2 0", "1"},
		{reflect.TypeFor[func(...int)](), "1 1 0 1", "1"},
		{reflect.TypeFor[func(...int) (int, bool)](), "1 1 2 1", "1"},
		{reflect.TypeOf(Receiver.Method), "1 2 1 1", "2"},
		{reflect.TypeFor[func() (int, bool)](), "1 0 2 0", "0"},
		{reflect.TypeFor[*func()](), "0 42 102 117 110 99 40 41", "!reflect: NumIn of non-func type *func()"},
	}
	var input strings.Builder
	for _, w := range witnesses {
		if got := actual(w.typ); got != w.want {
			log.Fatalf("Go NumIn(%v) = %q, want %q", w.typ, got, w.want)
		}
		fmt.Fprintln(&input, w.wire)
	}
	for i, got := range check.LeanRows("godiff-reflect-type-num-in", len(witnesses), strings.NewReader(input.String())) {
		if w := witnesses[i]; got != w.want {
			log.Fatalf("Lean NumIn(%v) = %q, want %q", w.typ, got, w.want)
		}
	}
	fmt.Printf("Go and Lean passed %d input-count controls.\n", len(witnesses))
}
