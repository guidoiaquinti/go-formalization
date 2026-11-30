package types

import (
	"encoding/gob"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanObjectID(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_OBJECT_ID"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(f)
	pkgs := []*Package{nil, NewPackage("", "empty"), NewPackage("alpha/a", "a"), NewPackage("alpha/a", "renamed"), NewPackage("beta/b", "b")}
	code := func(s string) string {
		values := make([]string, len(s))
		for i := range len(s) {
			values[i] = strconv.Itoa(int(s[i]))
		}
		return strings.Join(values, ",")
	}
	for i := 0; ; i++ {
		var c struct {
			P, Q         int
			Name, Lookup string
			Fold         bool
			Want         string
		}
		if err := dec.Decode(&c); errors.Is(err, io.EOF) {
			if i == 0 {
				t.Fatal("no object identifier fixtures")
			}
			t.Logf("all pinned identifier helpers matched %d rows", i)
			return
		} else if err != nil {
			t.Fatal(err)
		}
		p, q := pkgs[c.P], pkgs[c.Q]
		obj := NewVar(0, p, c.Name, Typ[Int])
		got := fmt.Sprintf("%t|%s|%t|%s|%t|%t", isExported(c.Name), code(Id(p, c.Name)), obj.Exported(),
			code(obj.Id()), obj.sameId(q, c.Lookup, c.Fold), samePkg(p, q))
		if got != c.Want {
			t.Fatalf("row %d (%+v): Go = %q, want %q", i, c, got, c.Want)
		}
	}
}
