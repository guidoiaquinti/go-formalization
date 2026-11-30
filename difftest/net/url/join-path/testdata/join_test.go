package url

import (
	"encoding/gob"
	"errors"
	"io"
	"os"
	"slices"
	"testing"
)

func TestGoLeanJoinPath(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_URL_JOIN_PATH_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(f)
	for i := 0; ; i++ {
		var c struct {
			Path, Raw, WantPath, WantRaw, Escape string
			Elements                             []string
			Invalid                              bool
		}
		if err := dec.Decode(&c); errors.Is(err, io.EOF) {
			if i == 0 {
				t.Fatal("no URL join fixtures")
			}
			t.Logf("%d cases agree with pinned Go for JoinPath and joinPath", i)
			return
		} else if err != nil {
			t.Fatal(err)
		}
		orig := URL{Scheme: "x", User: UserPassword("user", "secret"), Host: "host",
			Path: c.Path, RawPath: c.Raw, RawQuery: "q=1", Fragment: "frag", ForceQuery: true}
		u, want := orig, orig
		want.Path, want.RawPath = c.WantPath, c.WantRaw
		elems := slices.Clone(c.Elements)
		var wantErr error
		if c.Invalid {
			wantErr = EscapeError(c.Escape)
		}
		private, err := u.joinPath(elems...)
		public := u.JoinPath(elems...)
		if err != wantErr || private == nil || public == nil || private == &u || public == &u ||
			*private != want || *public != want || u != orig || !slices.Equal(elems, c.Elements) {
			t.Fatalf("row %d path=%q raw=%q elems=%q: got private %+v, public %+v, err %v, receiver %+v, want %+v and err %v",
				i, c.Path, c.Raw, c.Elements, private, public, err, u, want, wantErr)
		}
	}
}
