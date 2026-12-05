package main

import (
	"errors"
	"fmt"
	"log"
	"reflect"
	"strings"
)

func panics(f func()) (result bool) {
	defer func() { result = recover() != nil }()
	f()
	return false
}

func main() {
	text := "prefix\x00\xff\xfe\r\ninside"
	native := errors.New(text)
	if got := native.Error(); got != text {
		log.Fatalf("Error changed the byte sequence: %q", got)
	}
	repaired := strings.ToValidUTF8(text, "?")
	if repaired == text {
		log.Fatal("fixture accepted malformed UTF-8 repair")
	}
	nilReceiver := reflect.Zero(reflect.TypeOf(native)).Interface().(error)
	if !panics(func() { nilReceiver.Error() }) {
		log.Fatal("Error on a nil receiver returned")
	}
	fmt.Println("errorString.Error byte preservation and typed nil controls passed")
}
