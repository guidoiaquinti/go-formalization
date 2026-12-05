package reflect_test

import (
	"reflect"
	"testing"
)

type leanReviewByte uint8
type leanReviewText string
type leanReviewOtherText string

func TestGoLeanReviewCvtBytesString(t *testing.T) {
	backing := []leanReviewByte{'X', 0x80, 0, 'Z'}
	hidden := struct{ bytes []leanReviewByte }{backing[1:3:3]}
	private := reflect.ValueOf(&hidden).Elem().Field(0)
	for _, c := range []struct {
		source   reflect.Value
		target   reflect.Type
		want     string
		readOnly bool
	}{
		{reflect.ValueOf([]byte(nil)), reflect.TypeFor[leanReviewText](), "", false},
		{reflect.ValueOf([]byte{}), reflect.TypeFor[leanReviewOtherText](), "", false},
		{private, reflect.TypeFor[leanReviewOtherText](), "\x80\x00", true},
		{reflect.ValueOf(backing[:3]), reflect.TypeFor[leanReviewText](), "X\x80\x00", false},
	} {
		result, normalized := reflect.GoLeanCvtBytesString(c.source, c.target)
		if !normalized || result.Type() != c.target || result.CanAddr() ||
			result.CanInterface() == c.readOnly || result.String() != c.want {
			t.Fatalf("conversion of %v to %v: got %q with type=%v, addressable=%t CanInterface=%t",
				c.source.Type(), c.target, result.String(), result.Type(), result.CanAddr(), result.CanInterface())
		}
	}
	first, _ := reflect.GoLeanCvtBytesString(private, reflect.TypeFor[string]())
	backing[1] = 'Q'
	second, _ := reflect.GoLeanCvtBytesString(private, reflect.TypeFor[string]())
	if first.String() != "\x80\x00" || second.String() != "Q\x00" {
		t.Fatalf("strings across source write = %q and %q", first.String(), second.String())
	}
}
