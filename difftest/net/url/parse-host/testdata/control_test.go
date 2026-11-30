package url

import (
	"errors"
	"net/netip"
	"strings"
	"testing"
)

func TestGoLeanParseHostReview(t *testing.T) {
	fixtures := []struct {
		setting, scheme, host, want, message string
		typedEscape, wrappedAddress          bool
	}{
		{"1", "http", "a:1,b:2", "", "invalid port \":1,b:2\" after host", false, false},
		{"0", "https", "a:1,b:2", "a:1,b:2", "", false, false},
		{"1", "postgres", "a:1,b:2", "a:1,b:2", "", false, false},
		{"1", "https", "[fe80::1%25en0]:42", "[fe80::1%en0]:42", "", false, false},
		{"0", "", "[::ffff:192.0.2.1]", "[::ffff:192.0.2.1]", "", false, false},
		{"1", "", "[127.0.0.1]", "", "invalid IP-literal", false, false},
		{"1", "", "[::1", "", "missing ']' in host", false, false},
		{"1", "", "[::g]", "", "", false, true},
		{"1", "", "[::1]:two", "", "invalid port \":two\" after host", false, false},
		{"1", "", "%", "", "", true, false},
	}
	type parser func(*testing.T, string, string) (string, error)
	implementations := []struct {
		name string
		run  parser
		want int
	}{
		{"Go", func(_ *testing.T, scheme, host string) (string, error) {
			return parseHost(scheme, host)
		}, 0},
		{"always use permissive colon handling", func(t *testing.T, scheme, host string) (string, error) {
			t.Setenv("GODEBUG", "goindex=0,urlstrictcolons=0")
			return parseHost(scheme, host)
		}, 1},
		{"leave the zone delimiter escaped", func(_ *testing.T, scheme, host string) (string, error) {
			out, err := parseHost(scheme, host)
			if err == nil && strings.HasPrefix(host, "[") && strings.Contains(host, "%25") {
				out = strings.Replace(out, "%", "%25", 1)
			}
			return out, err
		}, 1},
		{"accept bracketed IPv4", func(_ *testing.T, scheme, host string) (string, error) {
			if inside, ok := strings.CutPrefix(host, "["); ok {
				if addr, err := netip.ParseAddr(strings.TrimSuffix(inside, "]")); err == nil && addr.Is4() {
					return host, nil
				}
			}
			return parseHost(scheme, host)
		}, 1},
	}
	for _, impl := range implementations {
		failures := 0
		for _, c := range fixtures {
			t.Setenv("GODEBUG", "goindex=0,urlstrictcolons="+c.setting)
			got, err := impl.run(t, c.scheme, c.host)
			match := false
			switch {
			case c.typedEscape:
				match = err == EscapeError("%")
			case c.wrappedAddress:
				_, addrErr := netip.ParseAddr("::g")
				inner := errors.Unwrap(err)
				match = inner != nil && inner.Error() == addrErr.Error() && err.Error() == "invalid host: "+addrErr.Error()
			case c.message != "":
				match = err != nil && err.Error() == c.message
			default:
				match = err == nil
			}
			if got != c.want || !match {
				t.Logf("%s: setting=%s scheme=%q host=%q returned %q and %v", impl.name, c.setting, c.scheme, c.host, got, err)
				failures++
			}
		}
		t.Logf("%s disagreed on %d of %d fixtures", impl.name, failures, len(fixtures))
		if failures != impl.want {
			t.Errorf("%s: got %d mismatches, want %d", impl.name, failures, impl.want)
		}
	}
}
