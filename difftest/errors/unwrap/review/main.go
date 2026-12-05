package main

import (
	"errors"
	"fmt"
	"log"
)

type multi struct{ calls int }

func (*multi) Error() string { return "multi" }
func (m *multi) Unwrap() []error {
	m.calls++
	return []error{errors.New("nested")}
}

type single struct {
	calls *int
	out   error
}

func (single) Error() string { return "single" }
func (s single) Unwrap() error {
	(*s.calls)++
	return s.out
}

type onNil struct{ calls int }

func (*onNil) Error() string { return "typed nil" }
func (v *onNil) Unwrap() error {
	if v != nil {
		panic("expected typed nil receiver")
	}
	return nil
}

func main() {
	m := new(multi)
	calls := 0
	inner := single{calls: &calls, out: errors.New("leaf")}
	outer := single{calls: &calls, out: inner}
	if errors.Unwrap(m) != nil || m.calls != 0 {
		log.Fatal("multi-error Unwrap must never be called")
	}
	if got := errors.Unwrap(outer); got != inner || calls != 1 {
		log.Fatal("exactly one single-error Unwrap must run")
	}
	var typedNil *onNil
	if errors.Unwrap(typedNil) != nil {
		log.Fatal("typed nil single-error receiver has a nil outcome")
	}
	fmt.Println("Unwrap controls passed and distinguish recursion and multi-error dispatch")
}
