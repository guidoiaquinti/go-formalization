package url

import (
	"encoding/gob"
	"errors"
	"fmt"
	"io"
	"os"
	"runtime"
	"strings"
	"testing"
)

type referenceURLFields struct {
	Tag                                                 int
	Scheme, Opaque, User, Password, Host, Path, RawPath string
	RawQuery, Fragment, RawFragment                     string
}

func (f referenceURLFields) makeURL() *URL {
	if f.Tag == 0 {
		return nil
	}
	tag := f.Tag - 1
	var user *Userinfo
	switch tag / 4 {
	case 1:
		user = User(f.User)
	case 2:
		user = UserPassword(f.User, f.Password)
	}
	return &URL{Scheme: f.Scheme, Opaque: f.Opaque, User: user, Host: f.Host, Path: f.Path,
		RawPath: f.RawPath, RawQuery: f.RawQuery, Fragment: f.Fragment, RawFragment: f.RawFragment,
		OmitHost: tag%2 == 1, ForceQuery: tag/2%2 == 1}
}

// resolveSpec uses the pinned path primitive but decides which URL fields
// to inherit from the base separately.
func resolveSpec(base, ref *URL) *URL {
	if ref == nil || base == nil && ref.Scheme == "" {
		return nil
	}
	out := *ref
	if ref.Scheme != "" {
		_ = out.setPath(resolvePath(ref.EscapedPath(), ""))
		return &out
	}
	out.Scheme = base.Scheme
	if ref.Host != "" || ref.User != nil {
		_ = out.setPath(resolvePath(ref.EscapedPath(), ""))
		return &out
	}
	emptyPath := ref.Path == ""
	if ref.Opaque == "" && emptyPath && !ref.ForceQuery && ref.RawQuery == "" {
		out.RawQuery = base.RawQuery
		if ref.Fragment == "" {
			out.Fragment, out.RawFragment = base.Fragment, base.RawFragment
		}
	}
	if ref.Opaque != "" || emptyPath && base.Opaque != "" {
		if ref.Opaque == "" {
			out.Opaque = base.Opaque
		}
		out.User, out.Host, out.Path = nil, "", ""
		return &out
	}
	out.User, out.Host = base.User, base.Host
	_ = out.setPath(resolvePath(base.EscapedPath(), ref.EscapedPath()))
	return &out
}

func observeResolved(t *testing.T, call func() (*URL, error), wrapped bool) (text string, output *URL) {
	t.Helper()
	defer func() {
		if p := recover(); p != nil {
			err, ok := p.(runtime.Error)
			if !ok || err.Error() != "runtime error: invalid memory address or nil pointer dereference" {
				panic(p)
			}
			text, output = "panic", nil
		}
	}()
	u, err := call()
	return parseResultWire(t, u, err, wrapped), u
}

func optionalURLWire(u *URL) string {
	if u == nil {
		return "panic"
	}
	return urlStateWire(u)
}

func TestGoLeanResolveReference(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_NET_URL_REFERENCE"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	t.Setenv("GODEBUG", "goindex=0,urlstrictcolons=1")
	strict := true
	dec := gob.NewDecoder(file)
	for i := 0; ; i++ {
		var c struct {
			Strict        bool
			Base, Ref     referenceURLFields
			Input, Expect string
		}
		if err := dec.Decode(&c); errors.Is(err, io.EOF) {
			if i == 0 {
				t.Fatal("no reference cases")
			}
			t.Logf("%d cases agree with pinned ResolveReference and URL.Parse", i)
			return
		} else if err != nil {
			t.Fatal(err)
		}
		if c.Strict != strict {
			strict = c.Strict
			set := 0
			if strict {
				set = 1
			}
			if err := os.Setenv("GODEBUG", fmt.Sprintf("goindex=0,urlstrictcolons=%d", set)); err != nil {
				t.Fatal(err)
			}
		}
		base, ref := c.Base.makeURL(), c.Ref.makeURL()
		var priorBase, priorRef URL
		if base != nil {
			priorBase = *base
		}
		if ref != nil {
			priorRef = *ref
		}
		wantRef := resolveSpec(base, ref)
		gotRef, out := observeResolved(t, func() (*URL, error) { return base.ResolveReference(ref), nil }, false)
		if out != nil && (out == base || out == ref || wantRef == nil || out.User != wantRef.User) {
			t.Fatalf("case %d: resolution reused a URL or changed shallow credential identity", i)
		}
		parsedRef, err := referenceSpec(c.Input)
		var wantParse string
		if err != nil {
			wantParse = parseResultWire(t, nil, err, true)
		} else {
			wantParse = optionalURLWire(resolveSpec(base, parsedRef))
		}
		gotParse, out := observeResolved(t, func() (*URL, error) { return base.Parse(c.Input) }, true)
		if out != nil && out == base {
			t.Fatalf("case %d: Parse reused base URL", i)
		}
		if base != nil && *base != priorBase || ref != nil && *ref != priorRef {
			t.Fatalf("case %d: input URL changed", i)
		}
		got, want := strings.Join([]string{gotRef, gotParse}, "~"), optionalURLWire(wantRef)+"~"+wantParse
		if got != want || got != c.Expect {
			t.Fatalf("case %d mode strict=%t base=%+v ref=%+v input=%q: Go=%q Lean=%q spec=%q",
				i, strict, c.Base, c.Ref, c.Input, got, c.Expect, want)
		}
	}
}
