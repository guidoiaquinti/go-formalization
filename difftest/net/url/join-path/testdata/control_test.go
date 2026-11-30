package url

import (
	"path"
	"slices"
	"strings"
	"testing"
)

func TestGoLeanJoinPathReview(t *testing.T) {
	fixtures := []struct {
		path, raw         string
		elements          []string
		wantPath, wantRaw string
		wantErr           error
	}{
		{"a", "", []string{"../../b"}, "b", "", nil},
		{"/a", "", []string{"b//"}, "/a/b/", "", nil},
		{"/a", "", []string{"b/", ""}, "/a/b", "", nil},
		{"/a", "/%61", []string{"%2f"}, "/a//", "/%61/%2f", nil},
		{"/a", "/%61", []string{"%"}, "/a", "/%61", EscapeError("%")},
		{"", "", nil, "/", "", nil},
		{"/a//", "", nil, "/a/", "", nil},
	}
	type join func(*URL, ...string) (*URL, error)
	public := func(u *URL, elem ...string) (*URL, error) {
		return u.JoinPath(elem...), nil
	}
	implementations := []struct {
		name     string
		run      join
		public   bool
		wantDiff int
	}{
		{"pinned private joinPath", (*URL).joinPath, false, 0},
		{"pinned public JoinPath", public, true, 0},
		{"omit synthetic root", func(u *URL, elem ...string) (*URL, error) {
			v := *u
			base := u.EscapedPath()
			joined := path.Join(append([]string{base}, elem...)...)
			last := base
			if len(elem) != 0 {
				last = elem[len(elem)-1]
			}
			if strings.HasSuffix(last, "/") && !strings.HasSuffix(joined, "/") {
				joined += "/"
			}
			err := v.setPath(joined)
			return &v, err
		}, false, 2},
		{"discard trailing slash", func(u *URL, elem ...string) (*URL, error) {
			v, err := u.joinPath(elem...)
			last := u.EscapedPath()
			if len(elem) != 0 {
				last = elem[len(elem)-1]
			}
			if err == nil && strings.HasSuffix(last, "/") && v.Path != "/" {
				v.Path = strings.TrimSuffix(v.Path, "/")
			}
			return v, err
		}, false, 2},
		{"suppress private error", func(u *URL, elem ...string) (*URL, error) {
			return u.JoinPath(elem...), nil
		}, false, 1},
		{"return nil on public error", func(u *URL, elem ...string) (*URL, error) {
			v, err := u.joinPath(elem...)
			if err != nil {
				return nil, nil
			}
			return v, nil
		}, true, 1},
	}
	for _, impl := range implementations {
		failures := 0
		for _, c := range fixtures {
			orig := URL{Scheme: "https", Host: "example.invalid", User: User("user"),
				Path: c.path, RawPath: c.raw, RawQuery: "a=b", Fragment: "fragment"}
			u, want := orig, orig
			want.Path, want.RawPath = c.wantPath, c.wantRaw
			wantErr := c.wantErr
			if impl.public {
				wantErr = nil
			}
			elements := slices.Clone(c.elements)
			got, err := impl.run(&u, elements...)
			if got == nil || got == &u || *got != want || err != wantErr ||
				u != orig || !slices.Equal(elements, c.elements) {
				t.Logf("%s: base %q, raw %q, elements %q: got %+v and %v, want %+v and %v",
					impl.name, c.path, c.raw, c.elements, got, err, want, wantErr)
				failures++
			}
		}
		t.Logf("%s disagreed on %d of %d", impl.name, failures, len(fixtures))
		if failures != impl.wantDiff {
			t.Errorf("%s: got %d mismatches, want %d", impl.name, failures, impl.wantDiff)
		}
	}
}
