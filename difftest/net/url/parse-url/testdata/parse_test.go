package url

import (
	"encoding/gob"
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

func urlStateWire(u *URL) string {
	kind, name, password := "none", "", ""
	if u.User != nil {
		name = u.User.Username()
		p, yes := u.User.Password()
		password, kind = p, strconv.FormatBool(yes)
	}
	fields := []string{"ok"}
	for _, v := range []string{u.Scheme, u.Opaque, name, password, u.Host, u.Path, u.RawPath, u.RawQuery, u.Fragment, u.RawFragment} {
		fields = append(fields, hostWire(v))
	}
	return strings.Join(append(fields, kind, strconv.FormatBool(u.OmitHost), strconv.FormatBool(u.ForceQuery)), "|")
}

func errorCategory(err error) string {
	switch err.Error() {
	case "net/url: invalid control character in URL":
		return "control"
	case "empty url":
		return "empty"
	case "missing protocol scheme":
		return "scheme"
	case "invalid URI for request":
		return "request"
	case "first path segment in URL cannot contain colon":
		return "colon"
	case "net/url: invalid userinfo":
		return "userinfo"
	}
	return parseHostOutcome("", err)
}

func parseResultWire(t *testing.T, u *URL, err error, wrapped bool) string {
	t.Helper()
	if err == nil {
		if u == nil {
			t.Fatal("unexpected nil URL without error")
		}
		return urlStateWire(u)
	}
	if u != nil {
		t.Fatalf("got URL %+v on parse failure", u)
	}
	if wrapped {
		outer, ok := err.(*Error)
		if !ok || outer.Op != "parse" || outer.Err == nil {
			t.Fatalf("failed wrapper returned %T %+v", err, err)
		}
		return "parse:" + hostWire(outer.URL) + ":" + errorCategory(outer.Err)
	}
	return errorCategory(err)
}

var parseSchemePattern = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9+.-]*:`)

// coreSpec uses regex scheme recognition, split components for query and
// authority, and the pinned authority and decoded-path primitives.
func coreSpec(input string, request bool) (*URL, error) {
	for i := range len(input) {
		if input[i] < 32 || input[i] == 127 {
			return nil, errors.New("net/url: invalid control character in URL")
		}
	}
	switch {
	case request && input == "":
		return nil, errors.New("empty url")
	case input == "*":
		return &URL{Path: "*"}, nil
	case strings.HasPrefix(input, ":"):
		return nil, errors.New("missing protocol scheme")
	}
	u := new(URL)
	scheme := parseSchemePattern.FindString(input)
	if scheme != "" {
		u.Scheme = strings.ToLower(strings.TrimSuffix(scheme, ":"))
	}
	parts := strings.Split(input[len(scheme):], "?")
	path := parts[0]
	if len(parts) == 2 && parts[1] == "" {
		u.ForceQuery = true
	} else {
		u.RawQuery = strings.Join(parts[1:], "?")
	}
	pathParts := strings.Split(path, "/")
	if pathParts[0] != "" || len(pathParts) == 1 {
		switch {
		case u.Scheme != "":
			u.Opaque = path
			return u, nil
		case request:
			return nil, errors.New("invalid URI for request")
		case strings.ContainsRune(pathParts[0], ':'):
			return nil, errors.New("first path segment in URL cannot contain colon")
		}
	}
	if len(pathParts) >= 3 && pathParts[0] == "" && pathParts[1] == "" &&
		(u.Scheme != "" || !request && (len(pathParts) == 3 || pathParts[2] != "")) {
		var err error
		u.User, u.Host, err = parseAuthority(u.Scheme, pathParts[2])
		if err != nil {
			return nil, err
		}
		path = ""
		if len(pathParts) > 3 {
			path = "/" + strings.Join(pathParts[3:], "/")
		}
	} else {
		u.OmitHost = u.Scheme != "" && len(pathParts) > 1 && pathParts[0] == ""
	}
	if err := u.setPath(path); err != nil {
		return nil, err
	}
	return u, nil
}

func referenceSpec(input string) (*URL, error) {
	head, fragment, _ := strings.Cut(input, "#")
	u, err := coreSpec(head, false)
	if err != nil {
		return nil, &Error{"parse", head, err}
	}
	if fragment != "" {
		if err := u.setFragment(fragment); err != nil {
			return nil, &Error{"parse", input, err}
		}
	}
	return u, nil
}

func TestGoLeanParseURL(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_NET_URL_PARSE"))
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
			Input, Expect string
		}
		if err := dec.Decode(&c); errors.Is(err, io.EOF) {
			if i == 0 {
				t.Fatal("no URL parser cases")
			}
			t.Logf("%d cases agree with all three pinned declarations and the component specification", i)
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
		ref, refErr := parse(c.Input, false)
		req, reqErr := parse(c.Input, true)
		pub, pubErr := Parse(c.Input)
		pubReq, pubReqErr := ParseRequestURI(c.Input)
		actual := strings.Join([]string{parseResultWire(t, ref, refErr, false), parseResultWire(t, req, reqErr, false),
			parseResultWire(t, pub, pubErr, true), parseResultWire(t, pubReq, pubReqErr, true)}, "~")
		ref, refErr = coreSpec(c.Input, false)
		req, reqErr = coreSpec(c.Input, true)
		pub, pubErr = referenceSpec(c.Input)
		pubReqErr = reqErr
		if reqErr != nil {
			pubReqErr = &Error{"parse", c.Input, reqErr}
		}
		spec := strings.Join([]string{parseResultWire(t, ref, refErr, false), parseResultWire(t, req, reqErr, false),
			parseResultWire(t, pub, pubErr, true), parseResultWire(t, req, pubReqErr, true)}, "~")
		if actual != spec || actual != c.Expect {
			t.Fatalf("case %d strict=%t input=%q: Go=%q Lean=%q spec=%q", i, strict, c.Input, actual, c.Expect, spec)
		}
	}
}
