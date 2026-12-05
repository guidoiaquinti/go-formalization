package doc

import (
	"bufio"
	"fmt"
	"go/ast"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"
	"testing"
)

func observeLookupType(r *reader, name string) (result *namedType, panicked bool) {
	defer func() { panicked = recover() != nil }()
	return r.lookupType(name), false
}

func lookupTypeWire(text string) string {
	raw := make([]string, len(text))
	for i := range len(text) {
		raw[i] = strconv.Itoa(int(text[i]))
	}
	return strings.Join(raw, ",")
}

func TestGoLeanLookupType(t *testing.T) {
	file, err := os.Create(os.Getenv("GOLEAN_DOC_LOOKUP_TYPE_ROWS"))
	if err != nil {
		t.Fatal(err)
	}
	out := bufio.NewWriter(file)
	emit := func(name string, kind, entry int) {
		t.Helper()
		var r *reader
		var existing *namedType
		const retainedDoc = "sentinel"
		guardKey := name + "\x00"
		guard := &namedType{name: guardKey}
		if kind != 0 {
			r = &reader{}
			if kind == 2 {
				r.types = map[string]*namedType{guardKey: guard}
				switch entry {
				case 1:
					r.types[name] = nil
				case 2:
					existing = &namedType{doc: retainedDoc, name: "unrelated name", decl: &ast.GenDecl{}, isStruct: true}
					r.types[name] = existing
				}
			}
		}

		got, panicked := observeLookupType(r, name)
		observation := ""
		ignored := name == "" || name == "_"
		switch {
		case ignored || (kind == 2 && entry == 1):
			if panicked || got != nil {
				t.Fatalf("lookupType(%q) = %p panic=%t, want nil", name, got, panicked)
			}
			observation = "nil"
		case kind != 2:
			if !panicked {
				t.Fatalf("lookupType(%q) returned on invalid storage %d", name, kind)
			}
			observation = "panic"
		case entry == 2:
			if panicked || got != existing || got.doc != retainedDoc || got.decl == nil ||
				!got.isStruct || got.name != "unrelated name" || got.methods != nil || got.embedded != nil {
				t.Fatalf("lookupType(%q) changed existing record", name)
			}
			observation = "existing:1"
		default:
			if panicked || got == nil || got == guard || r.types[name] != got ||
				r.lookupType(name) != got || got.name != name || got.doc != "" || got.decl != nil ||
				got.isEmbedded || got.isStruct || got.embedded == nil || len(got.embedded) != 0 ||
				got.values != nil || got.funcs == nil || len(got.funcs) != 0 ||
				got.methods == nil || len(got.methods) != 0 {
				t.Fatalf("lookupType(%q) created an incorrect placeholder: %+v", name, got)
			}
			got.funcs["probe"] = &Func{}
			if len(got.methods) != 0 {
				t.Fatal("funcs and methods unexpectedly share the same map")
			}
			delete(got.funcs, "probe")
			observation = fmt.Sprintf("insert:%s:%s:%t:%t:%t:%t:%t:%t:%t", lookupTypeWire(got.name),
				lookupTypeWire(got.doc), got.decl != nil, got.isEmbedded, got.isStruct,
				got.embedded != nil, got.values != nil, got.funcs != nil, got.methods != nil)
		}
		if kind == 2 {
			wantPresent := entry != 0 || !ignored
			wantAtName := existing
			if entry == 0 && !ignored {
				wantAtName = got
			}
			actual, present := r.types[name]
			wantLen := 1
			if wantPresent {
				wantLen++
			}
			if present != wantPresent || actual != wantAtName ||
				len(r.types) != wantLen || r.types[guardKey] != guard {
				t.Fatalf("unexpected map change for %q", name)
			}
		}
		fmt.Fprintf(out, "%d %d", kind, entry)
		for i := range len(name) {
			fmt.Fprintf(out, " %d", name[i])
		}
		fmt.Fprintf(out, "~%s\n", observation)
	}
	for kind := range 3 {
		emit("", kind, 2)
		emit("_", kind, 2)
		emit("\xff\x00", kind, 0)
	}
	emit("T", 2, 1)
	emit("T", 2, 2)
	emit("__", 2, 0)
	for i := range 256 {
		emit(string([]byte{byte(i)}), 2, i%3)
	}
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for range 17_000 {
			raw := make([]byte, rng.IntN(21))
			for i := range raw {
				raw[i] = byte(rng.Uint32())
			}
			emit(string(raw), rng.IntN(3), rng.IntN(3))
		}
	}
	if err := out.Flush(); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
}
