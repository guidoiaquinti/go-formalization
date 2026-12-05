package gob

import (
	"bufio"
	"bytes"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"reflect"
	"testing"
)

type helperInt int
type helperByte uint8
type helperByteSlice []helperByte
type helperSlice []helperInt
type helperArray [2]helperInt
type helperMap map[helperInt]string

type helperShape struct{ kind, a, b int }
type helperLocal struct {
	typ   reflect.Type
	shape helperShape
}

func TestGoLeanGobDecodeHelpers(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_GOB_DECODE_HELPERS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := bufio.NewWriter(f)
	localTypes := []reflect.Type{
		reflect.TypeFor[bool](), reflect.TypeFor[int64](), reflect.TypeFor[uint64](), reflect.TypeFor[float64](),
		reflect.TypeFor[complex128](), reflect.TypeFor[string](), reflect.TypeFor[[]byte](), reflect.TypeFor[any](),
	}
	ids := []typeId{tBool, tInt, tUint, tFloat, tComplex, tString, tBytes, tInterface}
	var local []helperLocal
	var remote []helperShape
	for i, r := range localTypes {
		shape := helperShape{i, 0, 0}
		local = append(local, helperLocal{r, shape}, helperLocal{reflect.PointerTo(r), shape})
		remote = append(remote, shape)
	}
	for _, entry := range []helperLocal{
		{reflect.TypeFor[helperInt](), helperShape{1, 0, 0}},
		{reflect.TypeFor[helperByte](), helperShape{2, 0, 0}},
		{reflect.TypeFor[helperByteSlice](), helperShape{6, 0, 0}},
		{reflect.TypeFor[helperSlice](), helperShape{9, 1, 0}},
		{reflect.TypeFor[helperArray](), helperShape{8, 2, 1}},
		{reflect.TypeFor[helperMap](), helperShape{10, 1, 5}},
		{reflect.TypeFor[struct{ X int }](), helperShape{11, 0, 0}},
		{reflect.TypeFor[chan int](), helperShape{12, 0, 0}},
	} {
		local = append(local, entry)
	}
	for _, a := range []int{0, 1, 2, 5} {
		for n := range 4 {
			shape := helperShape{8, n, a}
			local = append(local, helperLocal{reflect.ArrayOf(n, localTypes[a]), shape})
			remote = append(remote, shape)
		}
		shape := helperShape{9, a, 0}
		local = append(local, helperLocal{reflect.SliceOf(localTypes[a]), shape})
		remote = append(remote, shape)
		for _, b := range []int{0, 1, 2, 5} {
			shape := helperShape{10, a, b}
			local = append(local, helperLocal{reflect.MapOf(localTypes[a], localTypes[b]), shape})
			remote = append(remote, shape)
		}
	}
	remote = append(remote, helperShape{11, 0, 0})
	dec := NewDecoder(bytes.NewReader(nil))
	for j, r := range remote {
		id := typeId(65535 + j)
		if r.kind < 8 {
			id = ids[r.kind]
		} else {
			wire := new(wireType)
			switch r.kind {
			case 8:
				wire.ArrayT = &arrayType{Elem: ids[r.b], Len: r.a}
			case 9:
				wire.SliceT = &sliceType{Elem: ids[r.a]}
			case 10:
				wire.MapT = &mapType{Key: ids[r.a], Elem: ids[r.b]}
			case 11:
				wire.StructT = &structType{}
			}
			dec.wireType[id] = wire
		}
		for _, l := range local {
			want := l.shape.kind == 11 || l.shape == r
			got := dec.compatibleType(l.typ, id, make(map[reflect.Type]typeId))
			if got != want {
				t.Fatalf("compatibleType(%v,%+v) returned %t, want %t", l.typ, r, got, want)
			}
			fmt.Fprintf(rows, "0 %d %d %d %d %d %d|%t\n", l.shape.kind, l.shape.a, l.shape.b, r.kind, r.a, r.b, want)
		}
	}
	emit := func(input int64) {
		t.Helper()
		var wire bytes.Buffer
		if err := NewEncoder(&wire).Encode(input); err != nil {
			t.Fatal(err)
		}
		dec := NewDecoder(&wire)
		id := dec.decodeTypeSequence(false)
		if dec.err != nil || id != tInt {
			t.Fatalf("read singleton header: %v", dec.err)
		}
		payload := bytes.Clone(dec.buf.Bytes())
		var result int64
		target := reflect.ValueOf(&result).Elem()
		engine, err := dec.compileSingle(id, userType(target.Type()))
		if err != nil {
			t.Fatal(err)
		}
		dec.decodeSingle(engine, target)
		if result != input || dec.buf.Len() != 0 {
			t.Fatalf("singleton %d decoded to %d with %d remaining", input, result, dec.buf.Len())
		}
		fmt.Fprint(rows, "1")
		for _, b := range payload {
			fmt.Fprintf(rows, " %d", b)
		}
		fmt.Fprintf(rows, "|%d 0\n", input)
	}
	for _, edge := range []int64{math.MinInt64, math.MinInt64 + 1, -129, -128, -65, -64, -1, 0, 1, 63, 64, 127, 128, 255, 256, math.MaxInt64 - 1, math.MaxInt64} {
		emit(edge)
	}
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for range 17000 {
			emit(int64(rng.Uint64()))
		}
	}
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
