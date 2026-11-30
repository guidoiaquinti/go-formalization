package types

import (
	"encoding/gob"
	"io"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanSignatureMetadata(t *testing.T) {
	testGoLeanSignatureMetadata(t, 65)
}

func testGoLeanSignatureMetadata(t *testing.T, expectedRows int) {
	t.Helper()
	f, err := os.Open(os.Getenv("GOLEAN_SIGNATURE_METADATA"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(f)
	recv := NewVar(0, nil, "recv", Typ[String])
	params := NewTuple(NewVar(0, nil, "arg", NewSlice(Typ[Int])))
	results := NewTuple(NewVar(0, nil, "result", Typ[Bool]))
	tparams := bindTParams([]*TypeParam{NewTypeParam(NewTypeName(0, nil, "T", nil), nil)})
	rparams := bindTParams([]*TypeParam{NewTypeParam(NewTypeName(0, nil, "T", nil), nil)})
	ids := map[any]string{recv: "1", tparams: "2", rparams: "3", params: "4", results: "5",
		(*Var)(nil): "nil", (*TypeParamList)(nil): "nil", (*Tuple)(nil): "nil"}
	id := func(v any) string {
		if key, ok := ids[v]; ok {
			return key
		}
		t.Fatalf("unexpected return identity %T", v)
		return ""
	}
	read := func(probe func() string) (out string) {
		defer func() {
			if recover() != nil {
				out = "panic"
			}
		}()
		return probe()
	}
	for i := 0; ; i++ {
		var c struct {
			Live bool
			Mask int
			Want string
		}
		if err := dec.Decode(&c); err == io.EOF && i == expectedRows {
			t.Logf("direct signature metadata matched %d fixtures", i)
			return
		} else if err != nil {
			t.Fatalf("row %d: %v", i, err)
		}
		var s *Signature
		if c.Live {
			s = &Signature{}
			field := func(bit int) bool { return c.Mask&(1<<bit) != 0 }
			if field(0) {
				s.recv = recv
			}
			if field(1) {
				s.tparams = tparams
			}
			if field(2) {
				s.rparams = rparams
			}
			if field(3) {
				s.params = params
			}
			if field(4) {
				s.results = results
			}
			s.variadic = field(5)
		}
		u, ok := s.Underlying().(*Signature)
		if !ok || u != s {
			t.Fatalf("row %d: underlying changed signature pointer identity", i)
		}
		under := "signature:nil"
		if u != nil {
			under = "signature:7"
		}
		got := strings.Join([]string{
			read(func() string { return id(s.Recv()) }),
			read(func() string { return id(s.TypeParams()) }),
			read(func() string { return id(s.RecvTypeParams()) }),
			read(func() string { return id(s.Params()) }),
			read(func() string { return id(s.Results()) }),
			read(func() string { return strconv.FormatBool(s.Variadic()) }),
			under,
		}, "|")
		if got != c.Want {
			t.Fatalf("row %d (%+v): Go %q, Lean %q", i, c, got, c.Want)
		}
	}
}
