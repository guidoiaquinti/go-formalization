package zip

import (
	"io"
	"reflect"
	"sync"
	"testing"
)

func TestGoLeanRegisterCodecsControl(t *testing.T) {
	t.Run("compressor", func(t *testing.T) {
		compress := Compressor(func(w io.Writer) (io.WriteCloser, error) {
			return &nopCloser{w}, nil
		})
		checkNilCodecControl(t, &compressors, RegisterCompressor, compress, "compressor already registered")
	})
	t.Run("decompressor", func(t *testing.T) {
		decompress := Decompressor(io.NopCloser)
		checkNilCodecControl(t, &decompressors, RegisterDecompressor, decompress, "decompressor already registered")
	})
}

func checkNilCodecControl[C any](t *testing.T, table *sync.Map, register func(uint16, C), callback C, duplicate string) {
	t.Helper()
	const method, peer uint16 = 64991, 64992
	for _, key := range []uint16{method, peer} {
		if _, present := table.Load(key); present {
			t.Fatalf("control key %d is already registered", key)
		}
		t.Cleanup(func() { table.Delete(key) })
	}
	run := func(f func()) (fault any) {
		defer func() { fault = recover() }()
		f()
		return nil
	}
	register(peer, callback)
	var nilCallback C
	if fault := run(func() { register(method, nilCallback) }); fault != nil {
		t.Fatalf("registering typed nil panicked: %v", fault)
	}
	if fault := run(func() { register(method, callback) }); fault != duplicate {
		t.Fatalf("duplicate panic = %v, want %q", fault, duplicate)
	}
	value, present := table.Load(method)
	registered, typed := value.(C)
	if !present || !typed || !reflect.ValueOf(registered).IsNil() {
		t.Fatalf("duplicate replaced typed nil with %#v", value)
	}
	value, present = table.Load(peer)
	if !present || reflect.ValueOf(value).Pointer() != reflect.ValueOf(callback).Pointer() {
		t.Fatal("registration changed the peer callback")
	}

	// The mutant treats a stored nil function like an absent key.
	mutant := func() {
		stored, present := table.Load(method)
		if present && !reflect.ValueOf(stored).IsNil() {
			panic(duplicate)
		}
		table.Store(method, callback)
	}
	fault := run(mutant)
	value, present = table.Load(method)
	if fault != nil || !present || reflect.ValueOf(value).Pointer() != reflect.ValueOf(callback).Pointer() {
		t.Fatalf("nil-as-absent mutant did not install replacement: fault=%v value=%#v", fault, value)
	}
	t.Log("pinned Go rejected the duplicate and retained typed nil; mutant replaced it")
}
