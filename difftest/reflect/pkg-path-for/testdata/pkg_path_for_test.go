package reflect_test

import (
	"fmt"
	"os"
	"reflect"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"
	"time"
	"unsafe"
)

type helperPath名 int
type helperPathGeneric[T any] struct{ Value T }

func (helperPath名) Method() {}

func TestGoLeanPkgPathFor(t *testing.T) {
	var rows strings.Builder
	seenNamed, seenUnnamed, seenUnnamedUncommon := false, false, false
	namedWithoutMetadata := 0
	emit := func(typ reflect.Type, want string) {
		t.Helper()
		got := reflect.GoLeanPkgPathFor(typ)
		if got != want {
			t.Fatalf("pkgPathFor(%v) = %q, want %q", typ, got, want)
		}
		named, present, metadata := reflect.GoLeanPkgPathMetadata(typ)
		seenNamed = seenNamed || (named && present && want != "")
		if named && !present {
			namedWithoutMetadata++
		}
		seenUnnamed = seenUnnamed || !named
		seenUnnamedUncommon = seenUnnamedUncommon || (!named && present)
		n, m := 0, 0
		if named {
			n = 1
		}
		if present {
			m = 1
		}
		fmt.Fprintf(&rows, "1 %d %d", n, m)
		for _, point := range metadata {
			fmt.Fprintf(&rows, " %d", point)
		}
		fmt.Fprintf(&rows, "|path:%s\n", got)
	}
	for _, c := range []struct {
		descriptor reflect.Type
		want       string
	}{
		{reflect.TypeFor[int](), ""},
		{reflect.TypeFor[unsafe.Pointer](), "unsafe"},
		{reflect.TypeFor[helperPath名](), "reflect_test"},
		{reflect.TypeFor[helperPathGeneric[time.Time]](), "reflect_test"},
		{reflect.TypeFor[helperPathGeneric[*atomic.Pointer[int]]](), "reflect_test"},
		{reflect.TypeFor[time.Duration](), "time"},
		{reflect.TypeFor[atomic.Pointer[int]](), "sync/atomic"},
		{reflect.TypeFor[struct{ helperPath名 }](), ""},
		{reflect.TypeFor[struct{ hidden time.Duration }](), ""},
		{reflect.TypeFor[interface{ String() string }](), ""},
		{reflect.TypeFor[func(time.Duration) bool](), ""},
	} {
		emit(c.descriptor, c.want)
	}
	for _, element := range []reflect.Type{reflect.TypeFor[helperPath名](), reflect.TypeFor[time.Time](), reflect.TypeFor[atomic.Pointer[int]]()} {
		for _, typ := range []reflect.Type{
			reflect.PointerTo(element), reflect.SliceOf(element), reflect.ArrayOf(5, element),
			reflect.ChanOf(reflect.RecvDir, element), reflect.MapOf(reflect.TypeFor[string](), element),
			reflect.StructOf([]reflect.StructField{{Name: "Data", Type: element}}),
		} {
			emit(typ, "")
		}
	}
	if !seenNamed || !seenUnnamed || !seenUnnamedUncommon {
		t.Fatal("missing named or uncommon-metadata projection")
	}
	t.Logf("%d native descriptors without uncommon metadata among named types", namedWithoutMetadata)
	func() {
		defer func() {
			if p := recover(); p == nil {
				t.Fatal("pkgPathFor(nil) unexpectedly returned")
			} else if _, ok := p.(runtime.Error); !ok {
				t.Fatalf("pkgPathFor(nil) panic=%T %v, want runtime.Error", p, p)
			}
		}()
		reflect.GoLeanPkgPathFor(nil)
	}()
	fmt.Fprintln(&rows, "0|nil descriptor panic")
	if err := os.WriteFile(os.Getenv("GOLEAN_REFLECT_PKG_PATH_FOR"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
