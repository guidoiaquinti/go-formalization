package main

import (
	"errors"
	"fmt"
	"log"
	"reflect"
)

type unwrapper interface{ Unwrap() []error }

func verify(unwrap func() []error, first, second, replacement error) bool {
	returned := unwrap()
	if len(returned) != 2 || cap(returned) != 2 || returned[0] != first || returned[1] != second {
		return false
	}
	returned[1] = replacement
	return unwrap()[1] == replacement
}

func panics(f func()) (result bool) {
	defer func() { result = recover() != nil }()
	f()
	return false
}

func main() {
	first, second := errors.New("same"), errors.New("same")
	replacement := errors.New("replacement")
	joined := errors.Join(first, second).(unwrapper)
	clone := func() []error {
		copied := make([]error, 2)
		copy(copied, joined.Unwrap())
		return copied
	}
	if verify(clone, first, second, replacement) {
		log.Fatal("control accepted cloning the stored slice")
	}
	if !verify(joined.Unwrap, first, second, replacement) {
		log.Fatal("Unwrap did not preserve the capacity, slot identities and backing storage")
	}
	nilReceiver := reflect.Zero(reflect.TypeOf(joined)).Interface().(unwrapper)
	if !panics(func() { nilReceiver.Unwrap() }) {
		log.Fatal("Unwrap on a nil receiver returned")
	}
	fmt.Println("joinError.Unwrap backing mutation, identity and typed nil controls passed")
}
