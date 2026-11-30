package types

import (
	"bufio"
	"cmd/internal/src"
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanCompilerSignatureMeta(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_COMPILER_SIGNATURE_META"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(bufio.NewReader(f))
	base := newType(TINT)
	variadicType := NewSlice(base)
	for row := 0; ; row++ {
		var c struct {
			V    [6]int
			Want string
		}
		err := dec.Decode(&c)
		if err == io.EOF && row > 0 {
			t.Logf("%d pinned compiler signature rows", row)
			return
		}
		if err != nil {
			t.Fatal(err)
		}
		r, p, s, v := c.V[0], c.V[1], c.V[2], c.V[3]
		entries := make([]*Field, r+p+s)
		ids := map[*Field]int{nil: 0}
		for i := range entries {
			ty := base
			isVariadic := p > 0 && i == r+p-1 && v != 0
			if isVariadic {
				ty = variadicType
			}
			field := NewField(src.NoXPos, &Sym{Name: "arg"}, ty)
			field.SetIsDDD(isVariadic)
			ids[field], entries[i] = i+1, field
		}
		var rc *Field
		if r != 0 {
			rc = entries[0]
		}
		sig := NewSignature(rc, entries[r:r+p], entries[r+p:])
		all := sig.funcType().allParams
		id := func(field *Field) int {
			result, ok := ids[field]
			if !ok {
				t.Fatalf("row %d: unknown field identity", row)
			}
			return result
		}
		wire := func(fields []*Field, start int) string {
			if fields == nil {
				t.Fatalf("row %d: signature slice became nil", row)
			}
			if cap(fields) > 0 && &fields[:1][0] != &all[start] {
				t.Fatalf("row %d: lost shared signature backing", row)
			}
			tokens := make([]string, len(fields))
			for i, element := range fields {
				tokens[i] = strconv.Itoa(id(element))
			}
			return fmt.Sprintf("%d:%s", cap(fields), strings.Join(tokens, ","))
		}
		pi, ri := 0, 0
		if p > 0 {
			pi = id(sig.Param(c.V[4]))
		}
		if s > 0 {
			ri = id(sig.Result(c.V[5]))
		}
		got := strings.Join([]string{wire(sig.Recvs(), 0), wire(sig.Params(), r), wire(sig.Results(), r+p),
			wire(sig.RecvParamsResults(), 0), wire(sig.RecvParams(), 0), wire(sig.ParamsResults(), r),
			strconv.Itoa(sig.NumRecvs()), strconv.Itoa(sig.NumParams()), strconv.Itoa(sig.NumResults()),
			strconv.FormatBool(sig.IsVariadic()), strconv.Itoa(id(sig.Recv())), strconv.Itoa(pi), strconv.Itoa(ri)}, "|")
		if got != c.Want {
			t.Fatalf("row %d %+v: native %q oracle %q", row, c, got, c.Want)
		}
	}
}
