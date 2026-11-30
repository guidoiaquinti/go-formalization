package url

import (
	"path"
	"strings"
	"testing"
)

func TestGoLeanResolvePathReview(t *testing.T) {
	fixtures := []struct{ base, ref, want string }{
		{"", "", ""},
		{"/a/b", "c", "/a/c"},
		{"/a/b", "/c", "/c"},
		{"any", "/a/b/..", "/a/"},
		{"other", "/a/b/..", "/a/"},
		{"/a/b", "/a/.", "/a/"},
		{"", "//a///b", "//a///b"},
		{"", "/a/%2e/%2e%2e", "/a/%2e/%2e%2e"},
		{"", "/a/\x00/\xff", "/a/\x00/\xff"},
		{"/a/b", "../../c", "/c"},
		{"a//b", "", "/a//b"},
	}
	implementations := []struct {
		name string
		run  func(string, string) string
		want int
	}{
		{"Go", resolvePath, 0},
		{"append reference to the full base", func(base, ref string) string {
			if ref != "" && ref[0] != '/' && base != "" && !strings.HasSuffix(base, "/") {
				base += "/"
			}
			return resolvePath(base, ref)
		}, 1},
		{"normalize output with path.Clean", func(base, ref string) string {
			return path.Clean(resolvePath(base, ref))
		}, 6},
		{"decode escapes before resolving", func(base, ref string) string {
			if decoded, err := PathUnescape(ref); err == nil {
				ref = decoded
			}
			return resolvePath(base, ref)
		}, 1},
	}
	for _, impl := range implementations {
		failures := 0
		for _, c := range fixtures {
			if got := impl.run(c.base, c.ref); got != c.want {
				t.Logf("%s: base=%q ref=%q got %q, want %q", impl.name, c.base, c.ref, got, c.want)
				failures++
			}
		}
		t.Logf("%s disagreed on %d of %d fixtures", impl.name, failures, len(fixtures))
		if failures != impl.want {
			t.Errorf("%s: got %d mismatches, want %d", impl.name, failures, impl.want)
		}
	}
}
