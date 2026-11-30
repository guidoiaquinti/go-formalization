package types

import (
	"encoding/gob"
	"errors"
	"io"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanMethodSetViews(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_METHODSET_VIEWS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(f)
	alpha, beta := NewPackage("alpha/a", "a"), NewPackage("beta/b", "b")
	foreignAlpha := NewPackage("alpha/a", "other")
	recvType := NewNamed(NewTypeName(0, nil, "T", nil), NewStruct(nil, nil), nil)
	pkgs := []*Package{alpha, beta, nil, alpha, beta}
	names := []string{"M", "Z", "a", "a", "a"}
	pool := make([]*Selection, len(names))
	ids := map[*Selection]string{nil: "nil"}
	for i, name := range names {
		recv := NewVar(0, nil, "recv", recvType)
		method := NewFunc(0, pkgs[i], name, NewSignatureType(recv, nil, nil, nil, nil, false))
		pool[i] = &Selection{kind: MethodVal, recv: recvType, obj: method, index: []int{i}}
		ids[pool[i]] = strconv.Itoa(i + 1)
	}
	lookupPkgs := []*Package{nil, alpha, nil, foreignAlpha, beta, alpha, nil}
	lookupNames := []string{"M", "Z", "a", "a", "a", "b", "Q"}
	observe := func(f func() string) (result string) {
		defer func() {
			if recover() != nil {
				result = "panic"
			}
		}()
		return f()
	}
	for i := 0; ; i++ {
		var c struct {
			Present, Mask, Index, Key, Stop int
			Want                            string
		}
		if err := dec.Decode(&c); errors.Is(err, io.EOF) {
			if i == 0 {
				t.Fatal("no method set cases")
			}
			t.Logf("pinned method set matched %d rows", i)
			return
		} else if err != nil {
			t.Fatal(err)
		}
		var set *MethodSet
		if c.Present != 0 {
			set = &MethodSet{}
			for j, m := range pool {
				if c.Mask&(1<<j) != 0 {
					set.list = append(set.list, m)
				}
			}
		}
		seq := set.Methods()
		seen := 0
		yielded := observe(func() string {
			var visit []string
			seq(func(m *Selection) bool {
				visit = append(visit, ids[m])
				seen++
				return seen <= c.Stop
			})
			return strings.Join(visit, ",")
		})
		got := strings.Join([]string{
			observe(func() string { return strconv.Itoa(set.Len()) }),
			observe(func() string { return ids[set.At(c.Index)] }),
			observe(func() string { return ids[set.Lookup(lookupPkgs[c.Key], lookupNames[c.Key])] }),
			yielded,
			observe(func() string {
				var codes []string
				for _, ch := range set.String() {
					codes = append(codes, strconv.Itoa(int(ch)))
				}
				return strings.Join(codes, ",")
			}),
		}, "|")
		if got != c.Want {
			t.Fatalf("row %d (%+v): Go = %q, want %q", i, c, got, c.Want)
		}
	}
}
