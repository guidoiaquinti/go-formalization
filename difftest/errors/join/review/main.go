package main

import (
	"errors"
	"fmt"
	"log"
)

type mustNotFormat struct{}

func (*mustNotFormat) Error() string { panic("Join called Error") }

func main() {
	var pointer *mustNotFormat
	typedNil := error(pointer)
	inner := errors.Join(errors.New("a"), errors.New("b"))
	final := errors.New("last")
	input := []error{nil, typedNil, inner, nil, final}
	got := errors.Join(input...).(interface{ Unwrap() []error }).Unwrap()
	input[2] = nil
	if len(got) != 3 || cap(got) != 3 || got[0] != typedNil || got[1] != inner || got[2] != final {
		log.Fatal("Join must preserve typed nil, nesting, order and independent slice storage")
	}
	if errors.Join(nil, nil) != nil {
		log.Fatal("all nil slots must return nil")
	}
	fmt.Println("Join controls passed and distinguish filtering typed nil, flattening, and aliasing input")
}
