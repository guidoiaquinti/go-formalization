package reflect_test

import (
	"bufio"
	"encoding/json"
	"fmt"
	mathbig "math/big"
	randv2 "math/rand/v2"
	"net/netip"
	"os"
	"reflect"
	"sync/atomic"
	"testing"
	"time"
	"unsafe"
)

type pkgPathNumber int
type 日本語 string
type pkgPathBox[T any] struct{ Item T }
type pkgPathChannel chan<- 日本語
type pkgPathMap map[string]time.Duration
type pkgPathFunc func(...int) bool
type pkgPathAlias = atomic.Pointer[pkgPathNumber]

type pkgPathEmbedded int

func (pkgPathEmbedded) Exported() {}

func TestGoLeanRtypePkgPath(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_REFLECT_TYPE_PKG_PATH"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := bufio.NewWriter(f)
	var unnamed, namedWithoutMetadata, namedWithMetadata int
	emit := func(typ reflect.Type, want string) {
		t.Helper()
		got := typ.PkgPath()
		if got != want {
			t.Fatalf("PkgPath(%v) = %q, want %q", typ, got, want)
		}
		named, present, payload := reflect.GoLeanPkgPathMetadata(typ)
		if !named {
			unnamed++
		} else if !present {
			namedWithoutMetadata++
		} else {
			namedWithMetadata++
		}
		n, m := 0, 0
		if named {
			n = 1
		}
		if present {
			m = 1
		}
		fmt.Fprintf(rows, "%d %d", n, m)
		for _, point := range payload {
			fmt.Fprintf(rows, " %d", point)
		}
		fmt.Fprintf(rows, "||%s\n", got)
	}
	for _, witness := range []struct {
		typ  reflect.Type
		want string
	}{
		{reflect.TypeFor[bool](), ""}, {reflect.TypeFor[int](), ""}, {reflect.TypeFor[byte](), ""},
		{reflect.TypeFor[rune](), ""}, {reflect.TypeFor[complex128](), ""}, {reflect.TypeFor[error](), ""},
		{reflect.TypeFor[unsafe.Pointer](), "unsafe"},
		{reflect.TypeFor[pkgPathNumber](), "reflect_test"}, {reflect.TypeFor[日本語](), "reflect_test"},
		{reflect.TypeFor[pkgPathBox[time.Time]](), "reflect_test"},
		{reflect.TypeFor[pkgPathBox[*pkgPathBox[json.Number]]](), "reflect_test"},
		{reflect.TypeFor[pkgPathChannel](), "reflect_test"}, {reflect.TypeFor[pkgPathMap](), "reflect_test"},
		{reflect.TypeFor[pkgPathFunc](), "reflect_test"},
		{reflect.TypeFor[pkgPathAlias](), "sync/atomic"},
		{reflect.TypeFor[time.Duration](), "time"}, {reflect.TypeFor[json.Number](), "encoding/json"},
		{reflect.TypeFor[mathbig.Int](), "math/big"}, {reflect.TypeFor[netip.Addr](), "net/netip"},
		{reflect.TypeFor[randv2.PCG](), "math/rand/v2"}, {reflect.TypeFor[atomic.Pointer[int]](), "sync/atomic"},
	} {
		emit(witness.typ, witness.want)
	}
	for _, typ := range []reflect.Type{
		reflect.TypeFor[struct{ hidden time.Duration }](), reflect.TypeFor[func(time.Time) json.Number](),
		reflect.TypeFor[interface{ Read(json.Number) }](), reflect.TypeFor[*pkgPathBox[json.Number]](),
	} {
		emit(typ, "")
	}
	for _, element := range []reflect.Type{
		reflect.TypeFor[int](), reflect.TypeFor[pkgPathNumber](), reflect.TypeFor[pkgPathBox[json.Number]](),
		reflect.TypeFor[randv2.PCG](), reflect.TypeFor[atomic.Pointer[int]](),
	} {
		for _, typ := range []reflect.Type{
			reflect.PointerTo(element), reflect.SliceOf(element), reflect.ArrayOf(3, element),
			reflect.ChanOf(reflect.RecvDir, element), reflect.MapOf(reflect.TypeFor[string](), element),
		} {
			emit(typ, "")
		}
	}
	unnamedWithMethod := reflect.TypeFor[struct{ pkgPathEmbedded }]()
	if named, present, _ := reflect.GoLeanPkgPathMetadata(unnamedWithMethod); named || !present {
		t.Fatal("unnamed embedded-method descriptor lacks the expected uncommon metadata")
	}
	emit(unnamedWithMethod, "")
	if unnamed == 0 || namedWithMetadata == 0 {
		t.Fatal("missing named or unnamed descriptor witnesses")
	}
	t.Logf("%d unnamed, %d named without uncommon metadata, %d named with metadata",
		unnamed, namedWithoutMetadata, namedWithMetadata)
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
