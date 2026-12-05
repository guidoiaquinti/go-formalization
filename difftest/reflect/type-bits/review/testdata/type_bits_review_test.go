package reflect_test

import (
	"fmt"
	"reflect"
	"strconv"
	"testing"
)

type reviewComplex complex128
type reviewNonNumeric struct{ Item [16]byte }

func bitsReviewOutcome(call func() int) (out string) {
	defer func() {
		if caught := recover(); caught != nil {
			out = "!" + fmt.Sprint(caught)
		}
	}()
	return strconv.Itoa(call())
}

func TestGoLeanRtypeBitsReview(t *testing.T) {
	cases := []struct {
		typ  reflect.Type
		want string
	}{
		{reflect.TypeFor[int](), strconv.Itoa(strconv.IntSize)},
		{reflect.TypeFor[uintptr](), strconv.Itoa(strconv.IntSize)},
		{reflect.TypeFor[uint8](), "8"},
		{reflect.TypeFor[float32](), "32"},
		{reflect.TypeFor[complex64](), "64"},
		{reflect.TypeFor[reviewComplex](), "128"},
		{reflect.TypeFor[[1]complex128](), "!reflect: Bits of non-arithmetic Type [1]complex128"},
		{reflect.TypeFor[reviewNonNumeric](), "!reflect: Bits of non-arithmetic Type reflect_test.reviewNonNumeric"},
	}
	byteFailures, componentFailures, kindFailures := 0, 0, 0
	for _, c := range cases {
		if got := bitsReviewOutcome(c.typ.Bits); got != c.want {
			t.Errorf("%v: got %q, want %q", c.typ, got, c.want)
		}
		rawBits := int(c.typ.Size()) * 8
		kind := c.typ.Kind()
		if kind < reflect.Int || kind > reflect.Complex128 {
			if strconv.Itoa(rawBits) != c.want {
				kindFailures++
			}
			continue
		}
		if strconv.Itoa(int(c.typ.Size())) != c.want {
			byteFailures++
		}
		if kind == reflect.Complex64 || kind == reflect.Complex128 {
			rawBits /= 2
		}
		if strconv.Itoa(rawBits) != c.want {
			componentFailures++
		}
	}
	if got := bitsReviewOutcome(reflect.GoLeanNilRtypeBits); got != "!reflect: Bits of nil Type" {
		t.Errorf("nil receiver: got %q", got)
	}
	if byteFailures != 6 || componentFailures != 2 || kindFailures != 2 {
		t.Fatalf("mutation failures: raw bytes=%d; complex component width=%d; omitted kind check=%d",
			byteFailures, componentFailures, kindFailures)
	}
	t.Logf("Nine controls passed, rejecting %d bytes, %d component-width, %d omitted-kind outcomes.",
		byteFailures, componentFailures, kindFailures)
}
