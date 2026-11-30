package url

import (
	"errors"
	"strings"
	"testing"
)

func TestGoLeanParseAuthorityReview(t *testing.T) {
	fixtures := []struct {
		authority, name, password, host string
		hasUser, passwordSet            bool
		message                         string
		escape                          EscapeError
	}{
		{"host", "", "", "host", false, false, "", ""},
		{"@host", "", "", "host", true, false, "", ""},
		{"a@b@host", "a@b", "", "host", true, false, "", ""},
		{"a:@host", "a", "", "host", true, true, "", ""},
		{"a:b:c@host", "a", "b:c", "host", true, true, "", ""},
		{"a%40b:p%3Aq@[::1]", "a@b", "p:q", "[::1]", true, true, "", ""},
		{"?@host:x", "", "", "", false, false, "invalid port \":x\" after host", ""},
		{"?@host", "", "", "", false, false, "net/url: invalid userinfo", ""},
		{"%GG:%ZZ@host", "", "", "", false, false, "", "%GG"},
		{"a:%ZZ@host", "", "", "", false, false, "", "%ZZ"},
	}
	type parse func(string, string) (*Userinfo, string, error)
	implementations := []struct {
		name string
		run  parse
		want int
	}{
		{"Go", parseAuthority, 0},
		{"split at the first at sign", func(scheme, authority string) (*Userinfo, string, error) {
			first, host, found := strings.Cut(authority, "@")
			if found && strings.Contains(host, "@") {
				parsed, err := parseHost(scheme, host)
				if err != nil {
					return nil, "", err
				}
				return User(first), parsed, nil
			}
			return parseAuthority(scheme, authority)
		}, 1},
		{"split credentials at the last colon", func(scheme, authority string) (*Userinfo, string, error) {
			u, host, err := parseAuthority(scheme, authority)
			if err == nil && u != nil {
				info := authority[:strings.LastIndexByte(authority, '@')]
				if last := strings.LastIndexByte(info, ':'); last > strings.IndexByte(info, ':') {
					name, _ := PathUnescape(info[:last])
					password, _ := PathUnescape(info[last+1:])
					u = UserPassword(name, password)
				}
			}
			return u, host, err
		}, 1},
		{"treat an empty password as absent", func(scheme, authority string) (*Userinfo, string, error) {
			u, host, err := parseAuthority(scheme, authority)
			if err == nil && u != nil {
				if password, set := u.Password(); set && password == "" {
					u = User(u.Username())
				}
			}
			return u, host, err
		}, 1},
		{"validate user information before host", func(scheme, authority string) (*Userinfo, string, error) {
			if at := strings.LastIndexByte(authority, '@'); at >= 0 && !validUserinfo(authority[:at]) {
				return nil, "", errors.New("net/url: invalid userinfo")
			}
			return parseAuthority(scheme, authority)
		}, 1},
	}
	for _, impl := range implementations {
		failures := 0
		for _, c := range fixtures {
			u, host, err := impl.run("http", c.authority)
			var name, password string
			var set bool
			if u != nil {
				name = u.Username()
				password, set = u.Password()
			}
			matchError := err == nil
			if c.escape != "" {
				matchError = err == c.escape
			} else if c.message != "" {
				matchError = err != nil && err.Error() == c.message
			}
			if host != c.host || name != c.name || password != c.password || set != c.passwordSet ||
				(u != nil) != c.hasUser || !matchError {
				t.Logf("%s: authority=%q returned user=%#v host=%q err=%v", impl.name, c.authority, u, host, err)
				failures++
			}
		}
		t.Logf("%s disagreed on %d of %d fixtures", impl.name, failures, len(fixtures))
		if failures != impl.want {
			t.Errorf("%s: got %d mismatches, want %d", impl.name, failures, impl.want)
		}
	}
}
