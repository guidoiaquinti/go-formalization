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

func TestGoLeanSelectionFields(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_TYPES_SELECTION_FIELDS"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	dec := gob.NewDecoder(file)
	var receivers = []Type{nil, Typ[Int], NewPointer(Typ[Int])}
	var objects = []Object{nil, NewField(1, nil, "Field", Typ[Int], false),
		NewFunc(1, nil, "Method", NewSignatureType(nil, nil, nil, nil, nil, false))}
	recvIDs := map[Type]int{receivers[0]: 0, receivers[1]: 1, receivers[2]: 2}
	objIDs := map[Object]int{objects[0]: 0, objects[1]: 1, objects[2]: 2}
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
			Present, Indirect, HasIndex bool
			Kind, Recv, Obj             int
			Path                        []int
			Want                        string
		}
		if err := dec.Decode(&c); errors.Is(err, io.EOF) {
			if i == 0 {
				t.Fatal("no selection fields cases")
			}
			t.Logf("pinned selection fields match %d rows", i)
			return
		} else if err != nil {
			t.Fatal(err)
		}
		var s *Selection
		if c.Present {
			var path []int
			if c.HasIndex {
				path = append([]int{}, c.Path...)
			}
			s = &Selection{kind: SelectionKind(c.Kind), recv: receivers[c.Recv], obj: objects[c.Obj], index: path, indirect: c.Indirect}
		}
		got := strings.Join([]string{
			observe(func() string { return strconv.Itoa(int(s.Kind())) }),
			observe(func() string {
				id, ok := recvIDs[s.Recv()]
				return identity(id, ok)
			}),
			observe(func() string {
				id, ok := objIDs[s.Obj()]
				return identity(id, ok)
			}),
			observe(func() string {
				path := s.Index()
				if path == nil {
					return "nil"
				}
				fields := make([]string, len(path))
				for j, entry := range path {
					fields[j] = strconv.Itoa(entry)
				}
				return "[" + strings.Join(fields, ",") + "]"
			}),
			observe(func() string { return strconv.FormatBool(s.Indirect()) }),
		}, "|")
		if got != c.Want {
			t.Fatalf("selection row %d (%+v): Go = %q, want %q", i, c, got, c.Want)
		}
		if c.Present && len(c.Path) > 0 {
			path := s.Index()
			path[0] = c.Path[0] + 1
			if s.Index()[0] != c.Path[0]+1 {
				t.Fatalf("selection row %d copied the index storage", i)
			}
		}
	}
}

func identity(id int, found bool) string {
	if !found {
		return "unexpected identity"
	}
	return strconv.Itoa(id)
}
