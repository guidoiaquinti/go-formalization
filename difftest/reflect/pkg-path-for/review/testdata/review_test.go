package reflect_test

import (
	"net/url"
	"reflect"
	"runtime"
	"testing"
)

type pathReviewÉ int

func (pathReviewÉ) Example() {}

func TestGoLeanReviewPkgPathFor(t *testing.T) {
	cases := []struct {
		typ  reflect.Type
		want string
	}{
		{reflect.TypeFor[pathReviewÉ](), "reflect_test"},
		{reflect.TypeFor[url.URL](), "net/url"},
		{reflect.TypeFor[*pathReviewÉ](), ""},
		{reflect.TypeFor[*url.URL](), ""},
	}
	var emptyResult, useMetadata int
	for _, c := range cases {
		if got := reflect.GoLeanPkgPathFor(c.typ); got != c.want {
			t.Fatalf("%v: package %q, want %q", c.typ, got, c.want)
		}
		named, present, path := reflect.GoLeanPkgPathMetadata(c.typ)
		if c.want != "" {
			emptyResult++
		}
		if !named && present && path != "" {
			useMetadata++
		}
	}
	func() {
		defer func() {
			if _, ok := recover().(runtime.Error); !ok {
				t.Fatal("nil descriptor did not raise a runtime error")
			}
		}()
		reflect.GoLeanPkgPathFor(nil)
	}()
	if emptyResult != 2 || useMetadata == 0 {
		t.Fatalf("mutation witnesses: empty result=%d, unnamed with nonempty metadata=%d", emptyResult, useMetadata)
	}
	t.Logf("5 cases passed; always-empty disagrees on %d, ignoring namedness on %d", emptyResult, useMetadata)
}
