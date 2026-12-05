package reflect_test

import (
	"reflect"
	"strings"
	"testing"
)

type leanReviewText string
type leanReviewOctet uint8
type leanReviewOctets []leanReviewOctet

func TestGoLeanCvtStringBytesReview(t *testing.T) {
	const raw = "\x00\xffé\xc0\x80"
	x := leanReviewText(strings.Clone(raw))
	plain := reflect.ValueOf(x)
	addr := reflect.ValueOf(&x).Elem()
	private := reflect.ValueOf(&struct{ hidden leanReviewText }{x}).Elem().Field(0)
	embedded := reflect.ValueOf(&struct{ leanReviewText }{x}).Elem().Field(0)
	cases := []struct {
		src  reflect.Value
		want string
		ro   bool
	}{
		{plain, raw, false}, {addr, raw, false}, {private, raw, true}, {embedded, raw, true},
		{reflect.ValueOf(""), "", false},
	}
	for i, c := range cases {
		for _, target := range []reflect.Type{reflect.TypeFor[[]byte](), reflect.TypeFor[leanReviewOctets]()} {
			first, normalized := reflect.GoLeanCvtStringBytes(c.src, target)
			if !normalized || first.Type() != target || first.CanInterface() == c.ro ||
				first.CanSet() || first.CanAddr() || first.IsNil() || string(first.Bytes()) != c.want {
				t.Fatalf("case %d target %s: got type %v and bytes %x, want bytes %x and ro=%t",
					i, target, first.Type(), first.Bytes(), c.want, c.ro)
			}
			if !c.ro && c.want != "" {
				second, _ := reflect.GoLeanCvtStringBytes(c.src, target)
				first.Bytes()[0] = 0x7f
				first.Bytes()[len(c.want)-1] = 0x01
				if string(second.Bytes()) != c.want || c.src.String() != c.want {
					t.Fatalf("case %d target %s: mutating one result changed another result or the source", i, target)
				}
			}
		}
	}
	t.Log("10 independent byte and metadata cases passed")
}
