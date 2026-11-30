package json

import (
	"bufio"
	"encoding/gob"
	"fmt"
	"io"
	"math"
	"os"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"unsafe"
)

type metaEmptyInterface interface{}
type metaOneMethod interface{ M() }
type metaTwoMethods interface {
	M()
	N()
}
type metaNamedPointer *int
type metaBytes []byte
type metaString string

func TestGoLeanValueMeta(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_JSONV2_VALUE_META"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	count := 63328
	if override := os.Getenv("GOLEAN_JSONV2_VALUE_META_COUNT"); override != "" {
		count, err = strconv.Atoi(override)
		if err != nil || count <= 0 {
			t.Fatalf("invalid replay count %q", override)
		}
	}
	dec := gob.NewDecoder(bufio.NewReader(f))
	pointer := reflect.TypeFor[*int]()
	namedPointer := reflect.TypeFor[metaNamedPointer]()
	ifaces := []reflect.Type{reflect.TypeFor[any](), reflect.TypeFor[metaEmptyInterface](), reflect.TypeFor[metaOneMethod](), reflect.TypeFor[metaTwoMethods]()}
	types := []reflect.Type{nil, reflect.TypeFor[bool](), reflect.TypeFor[int](), reflect.TypeFor[int8](),
		reflect.TypeFor[int16](), reflect.TypeFor[int32](), reflect.TypeFor[int64](), reflect.TypeFor[uint](),
		reflect.TypeFor[uint8](), reflect.TypeFor[uint16](), reflect.TypeFor[uint32](), reflect.TypeFor[uint64](),
		reflect.TypeFor[uintptr](), reflect.TypeFor[float32](), reflect.TypeFor[float64](),
		reflect.TypeFor[complex64](), reflect.TypeFor[complex128](), nil, reflect.TypeFor[chan int](),
		reflect.TypeFor[func()](), reflect.TypeFor[any](), reflect.TypeFor[map[int]int](), pointer,
		reflect.TypeFor[[]int](), reflect.TypeFor[string](), reflect.TypeFor[struct{}](), reflect.TypeFor[unsafe.Pointer]()}
	bit := func(b bool) int {
		if b {
			return 1
		}
		return 0
	}
	for i := 0; ; i++ {
		var r struct {
			Kind, Length, Mode, Iface int
			Named                     bool
			Bytes, Want               string
		}
		if err := dec.Decode(&r); err == io.EOF && i == count {
			t.Logf("%d pinned reflected value rows", i)
			return
		} else if err != nil {
			t.Fatalf("row %d: %v", i, err)
		}
		typ := types[r.Kind]
		if reflect.Kind(r.Kind) == reflect.Array {
			typ = reflect.ArrayOf(r.Length, reflect.TypeFor[int]())
		}
		if typ == pointer && r.Named {
			typ = namedPointer
		}
		v := reflect.New(typ).Elem()
		switch v.Kind() {
		case reflect.Bool:
			v.SetBool(r.Mode != 0)
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
			if r.Mode != 0 {
				v.SetInt(-1)
			}
		case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
			if r.Mode != 0 {
				v.SetUint(1)
			}
		case reflect.Float32, reflect.Float64:
			v.SetFloat([]float64{0, 1, math.Copysign(0, -1), math.NaN()}[r.Mode])
		case reflect.String:
			v.SetString(strings.Repeat("é", r.Length/2) + strings.Repeat("a", r.Length%2))
		case reflect.Map:
			for n := range r.Length {
				if n == 0 {
					v.Set(reflect.MakeMap(typ))
				}
				v.SetMapIndex(reflect.ValueOf(n), reflect.ValueOf(n))
			}
		case reflect.Slice:
			if r.Length > 0 || r.Mode != 0 {
				v.Set(reflect.MakeSlice(typ, r.Length, r.Length+1))
			}
		case reflect.Pointer:
			if r.Mode != 0 {
				v.Set(reflect.New(typ.Elem()).Convert(typ))
			}
		case reflect.Interface:
			if r.Mode != 0 {
				// A typed-nil payload still makes the interface itself nonnil.
				v.Set(reflect.Zero(pointer))
			}
		}
		av := addressableValue{Value: v}
		gotType := indirectType(typ)
		if typ.Kind() == reflect.Pointer && indirectType(reflect.PointerTo(typ)) != typ {
			t.Fatal("indirectType did not unwrap exactly one pointer level")
		}
		dereferenced := gotType != typ
		if dereferenced && (typ.Kind() != reflect.Pointer || gotType != typ.Elem()) {
			t.Fatalf("row %d: indirectType returned the wrong element", i)
		}
		length := len64(r.Bytes)
		if len64([]byte(r.Bytes)) != length || len64(metaBytes(r.Bytes)) != length || len64(metaString(r.Bytes)) != length {
			t.Fatalf("row %d: generic len64 disagrees across byte and string types", i)
		}
		got := fmt.Sprintf("%d|%d|%d|%d|%d", bit(isLegacyEmpty(av)), sliceLen(v), bit(dereferenced), bit(isAnyType(ifaces[r.Iface])), length)
		if got != r.Want {
			t.Fatalf("row %d (%s): Go %q, Lean %q", i, typ, got, r.Want)
		}
	}
}
