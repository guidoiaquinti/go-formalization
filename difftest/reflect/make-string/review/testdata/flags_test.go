package reflect_test

import (
	"reflect"
	"testing"
)

type leanReviewMakeStringFirst string
type leanReviewMakeStringSecond string
type leanReviewEmbedded bool

func TestGoLeanReviewMakeString(t *testing.T) {
	addressable := reflect.ValueOf(new(uint16)).Elem()
	private := reflect.ValueOf(&struct{ hidden uint16 }{7}).Elem().Field(0)
	embedded := reflect.ValueOf(&struct{ leanReviewEmbedded }{true}).Elem().Field(0)
	for _, c := range []struct {
		source reflect.Value
		target reflect.Type
		text   string
		flags  uint
	}{
		{addressable, reflect.TypeFor[leanReviewMakeStringFirst](), "\x00A\xff", 152},
		{private, reflect.TypeFor[leanReviewMakeStringSecond](), "\x80\x00", 184},
		{embedded, reflect.TypeFor[leanReviewMakeStringFirst](), "é", 184},
		{reflect.ValueOf(false), reflect.TypeFor[leanReviewMakeStringSecond](), "", 152},
	} {
		got, flags := reflect.GoLeanMakeString(c.source, c.text, c.target)
		if got.String() != c.text || flags != c.flags || got.Type() != c.target ||
			got.CanAddr() || got.CanSet() || got.CanInterface() != (c.flags == 152) {
			t.Fatalf("makeString(%q, %v) = %q, type=%v flags=%#x",
				c.text, c.target, got.String(), got.Type(), flags)
		}
	}
}
