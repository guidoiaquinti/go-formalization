package url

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

func authorityWire(user *Userinfo, host string, err error) string {
	if err != nil {
		if err.Error() == "net/url: invalid userinfo" {
			return "userinfo"
		}
		return parseHostOutcome(host, err)
	}
	head := "ok:" + hostWire(host) + "|"
	if user == nil {
		return head + "none"
	}
	p, set := user.Password()
	return head + hostWire(user.Username()) + "|" + hostWire(p) + "|" + strconv.FormatBool(set)
}

func authoritySpec(scheme, authority string) string {
	parts := strings.Split(authority, "@")
	host, err := parseHost(scheme, parts[len(parts)-1])
	if len(parts) == 1 || err != nil {
		return authorityWire(nil, host, err)
	}
	info := strings.Join(parts[:len(parts)-1], "@")
	const allowed = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789-._~!$&'()*+,;=:%@"
	if strings.Trim(info, allowed) != "" {
		return "userinfo"
	}
	creds := strings.SplitN(info, ":", 2)
	name, err := PathUnescape(creds[0])
	if err != nil {
		return authorityWire(nil, "", err)
	}
	if len(creds) == 1 {
		return authorityWire(User(name), host, nil)
	}
	password, err := PathUnescape(creds[1])
	if err != nil {
		return authorityWire(nil, "", err)
	}
	return authorityWire(UserPassword(name, password), host, nil)
}

func TestGoLeanParseAuthority(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_URL_PARSE_AUTHORITY"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	t.Setenv("GODEBUG", "goindex=0,urlstrictcolons=1")
	strict := true
	dec := gob.NewDecoder(file)
	for i := 0; ; i++ {
		var c struct {
			Strict                 bool
			Scheme, Auth, Expected string
		}
		if err := dec.Decode(&c); errors.Is(err, io.EOF) {
			if i == 0 {
				t.Fatal("no authority cases")
			}
			t.Logf("%d authority cases agree with pinned Go and the component specification", i)
			return
		} else if err != nil {
			t.Fatal(err)
		}
		if c.Strict != strict {
			strict = c.Strict
			setting := 0
			if strict {
				setting = 1
			}
			if err := os.Setenv("GODEBUG", fmt.Sprintf("goindex=0,urlstrictcolons=%d", setting)); err != nil {
				t.Fatal(err)
			}
		}
		info, host, err := parseAuthority(c.Scheme, c.Auth)
		got := authorityWire(info, host, err)
		spec := authoritySpec(c.Scheme, c.Auth)
		if got != spec || c.Expected != spec || err != nil && (info != nil || host != "") {
			t.Fatalf("case %d scheme=%q authority=%q: Go=%q Lean=%q spec=%q", i, c.Scheme, c.Auth, got, c.Expected, spec)
		}
	}
}
