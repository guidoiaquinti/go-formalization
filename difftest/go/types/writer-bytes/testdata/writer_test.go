package types

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanWriterBytes(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_WRITER_BYTES"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(f)
	wantCount := 1747
	if override := os.Getenv("GOLEAN_WRITER_BYTES_COUNT"); override != "" {
		wantCount, err = strconv.Atoi(override)
		if err != nil || wantCount <= 0 {
			t.Fatalf("invalid replay count %q", override)
		}
	}
	var count int
	if err := dec.Decode(&count); err != nil || count != wantCount {
		t.Fatalf("invalid row count %d: %v", count, err)
	}
	encode := func(raw []byte) string {
		parts := make([]string, len(raw))
		for i, b := range raw {
			parts[i] = strconv.Itoa(int(b))
		}
		return strings.Join(parts, ",")
	}
	for i := range count {
		var r struct {
			Op, A, B int
			Values   []byte
			Want     string
		}
		if err := dec.Decode(&r); err != nil {
			t.Fatalf("row %d: %v", i, err)
		}
		got := func() (out string) {
			if r.Op == 5 {
				return strconv.Itoa(ndigits(r.A))
			}
			if r.Op <= 1 {
				defer func() {
					if p := recover(); p != nil {
						if msg, ok := p.(string); r.Op == 1 && r.B == 0 && ok && strings.Contains(msg, "assertion failed") {
							out = "assertion"
						} else {
							panic(p)
						}
					}
				}()
				buffers := [3]*bytes.Buffer{nil, bytes.NewBufferString("one"), bytes.NewBufferString("two")}
				contexts := [3]*Context{nil, NewContext(), NewContext()}
				var qf Qualifier
				calls := 0
				if r.Op == 0 && r.B != 0 {
					qf = func(pkg *Package) string {
						calls++
						return pkg.Path() + strconv.Itoa(r.B)
					}
				}
				makeWriter := func() *typeWriter {
					if r.Op == 0 {
						return newTypeWriter(buffers[r.A], qf)
					}
					return newTypeHasher(buffers[r.A], contexts[r.B])
				}
				w := makeWriter()
				fresh := makeWriter()
				if w == fresh || w.seen == nil || fresh.seen == nil || len(w.seen) != 0 || len(fresh.seen) != 0 {
					t.Fatal("writer or seen map was not fresh")
				}
				initiallyEmpty := len(w.seen) == 0
				w.seen[Typ[Int]] = true
				if fresh.seen[Typ[Int]] {
					t.Fatal("writer shared its seen map")
				}
				if calls != 0 {
					t.Fatal("constructor called qualifier")
				}
				q := 0
				if w.qf != nil {
					result := w.qf(NewPackage("path", "name"))
					if calls != 1 || result != "path"+strconv.Itoa(r.B) {
						t.Fatalf("wrong retained qualifier: %q", result)
					}
					q = r.B
				}
				b, c := -1, -1
				for j := range buffers {
					if w.buf == buffers[j] {
						b = j
					}
					if w.ctxt == contexts[j] {
						c = j
					}
				}
				return fmt.Sprintf("%d:%d:%d:%t:%t:%t:%t:%t", b, q, c,
					initiallyEmpty, w.tparams == nil, w.paramNames, w.tpSubscripts, w.pkgInfo)
			}
			var w typeWriter
			start := max(r.B, 0)
			input := r.Values[start:]
			initial := bytes.Clone(r.Values[:start])
			if r.B >= 0 {
				w.buf = bytes.NewBuffer(bytes.Clone(initial))
			}
			if r.A != 0 {
				w.ctxt = NewContext()
			}
			defer func() {
				if p := recover(); p != nil {
					if w.buf != nil && !bytes.Equal(w.buf.Bytes(), initial) {
						t.Fatal("panic changed the existing buffer")
					}
					if msg, ok := p.(string); r.Op == 4 && r.A != 0 && ok && msg == string(input) {
						out = "hash:" + encode([]byte(msg))
					} else if _, ok := p.(runtime.Error); r.B < 0 && ok {
						out = "buffer:"
					} else {
						panic(p)
					}
				}
			}()
			switch r.Op {
			case 2:
				w.byte(input[0])
			case 3:
				w.string(string(input))
			case 4:
				w.error(string(input))
			}
			return "bytes:" + encode(w.buf.Bytes())
		}()
		if got != r.Want {
			t.Fatalf("row %d %+v: Go %q, Lean %q", i, r, got, r.Want)
		}
	}
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		t.Fatalf("expected end of rows: %v", err)
	}
}
