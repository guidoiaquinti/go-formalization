package main

import (
	"fmt"
	"log"
	"math"
	"reflect"
	"runtime"
	"strconv"
	"sync/atomic"
	"unsafe"
)

func main() {
	var word uint64
	var padded struct {
		first byte
		value uint64
		last  byte
	}
	boundaryLength := math.MaxInt/2 + 1
	aboveLength := math.MaxInt/3 + 1
	wordArrayElem := reflect.TypeFor[uint16]()
	byteTriple := reflect.TypeFor[[3]byte]()
	zeroElem := reflect.TypeFor[[0]atomic.Uint64]()
	cases := []struct {
		typ  reflect.Type
		want uintptr
	}{
		{reflect.TypeFor[uint64](), unsafe.Sizeof(word)},
		{reflect.TypeFor[[8]byte](), 8},
		{reflect.TypeFor[[5]uint64](), 5 * unsafe.Sizeof(word)},
		{reflect.TypeOf(&padded).Elem(), unsafe.Sizeof(padded)},
		{reflect.ArrayOf(boundaryLength-1, wordArrayElem), uintptr(boundaryLength-1) * 2},
		{reflect.ArrayOf(boundaryLength, wordArrayElem), uintptr(boundaryLength) * 2},
		{reflect.ArrayOf(aboveLength, byteTriple), uintptr(aboveLength) * 3},
		{reflect.ArrayOf(math.MaxInt, zeroElem), 0},
	}
	alignFailures, signedFailures := 0, 0
	for _, c := range cases {
		got := c.typ.Size()
		if got != c.want {
			log.Fatalf("%v: Size=%d, want %d", c.typ, got, c.want)
		}
		if uintptr(c.typ.Align()) != c.want {
			alignFailures++
		}
		if strconv.FormatInt(int64(int(got)), 10) != strconv.FormatUint(uint64(c.want), 10) {
			signedFailures++
		}
	}
	sum := unsafe.Sizeof(padded.first) + unsafe.Sizeof(padded.value) + unsafe.Sizeof(padded.last)
	if sum == cases[3].want {
		log.Fatal("the padded aggregate did not distinguish field sizes from total size")
	}
	if alignFailures < 7 || signedFailures != 2 {
		log.Fatalf("mutation failures: alignment %d; signed reinterpretation %d", alignFailures, signedFailures)
	}
	fmt.Printf("%s/%s: %d controls passed; alignment and signed substitutions failed %d and %d.\n",
		runtime.GOOS, runtime.GOARCH, len(cases), alignFailures, signedFailures)
}
