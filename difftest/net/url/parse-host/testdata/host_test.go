package url

import (
	"encoding/gob"
	"errors"
	"fmt"
	"io"
	"net/netip"
	"os"
	"strconv"
	"strings"
	"testing"
)

func hostWire(s string) string {
	bytes := make([]string, len(s))
	for i := range bytes {
		bytes[i] = strconv.Itoa(int(s[i]))
	}
	return strings.Join(bytes, ",")
}

func parseHostOutcome(host string, err error) string {
	switch e := err.(type) {
	case nil:
		return "ok:" + hostWire(host)
	case EscapeError:
		return "escape:" + hostWire(string(e))
	case InvalidHostError:
		return "host:" + hostWire(string(e))
	}
	switch err.Error() {
	case "invalid IP-literal":
		return "literal"
	case "missing ']' in host":
		return "bracket"
	}
	if message, ok := strings.CutPrefix(err.Error(), "invalid port "); ok {
		if quoted, ok := strings.CutSuffix(message, " after host"); ok {
			if port, unquoteErr := strconv.Unquote(quoted); unquoteErr == nil {
				return "port:" + hostWire(port)
			}
		}
	}
	if inner := errors.Unwrap(err); inner != nil && err.Error() == "invalid host: "+inner.Error() {
		return "address:" + hostWire(inner.Error())
	}
	return "unexpected:" + err.Error()
}

// checkHostSpec uses split components rather than source indices, and
// delegates byte escapes and IP validation to their pinned primitives.
func checkHostSpec(strict bool, scheme, host string) string {
	portOK := func(port string) bool {
		if port == "" {
			return true
		}
		digits, ok := strings.CutPrefix(port, ":")
		return ok && strings.Trim(digits, "0123456789") == ""
	}
	switch opens := strings.Split(host, "["); len(opens) {
	case 1:
		parts := strings.Split(host, ":")
		if len(parts) > 1 {
			suffix := parts[len(parts)-1]
			if strict && (scheme == "http" || scheme == "https") {
				suffix = strings.Join(parts[1:], ":")
			}
			if port := ":" + suffix; !portOK(port) {
				return "port:" + hostWire(port)
			}
		}
		return parseHostOutcome(unescape(host, encodeHost))
	case 2:
		if opens[0] != "" {
			return "literal"
		}
		parts := strings.Split(opens[1], "]")
		if len(parts) == 1 {
			return "bracket"
		}
		port := parts[len(parts)-1]
		if !portOK(port) {
			return "port:" + hostWire(port)
		}
		literal := strings.Join(parts[:len(parts)-1], "]")
		address, zone, hasZone := strings.Cut(literal, "%25")
		decoded, err := unescape(address, encodeHost)
		if err != nil {
			return parseHostOutcome("", err)
		}
		if hasZone {
			decodedZone, err := unescape("%25"+zone, encodeZone)
			if err != nil {
				return parseHostOutcome("", err)
			}
			decoded += decodedZone
		}
		ip, err := netip.ParseAddr(decoded)
		if err != nil {
			return "address:" + hostWire(err.Error())
		}
		if ip.Is4() {
			return "literal"
		}
		return "ok:" + hostWire("["+decoded+"]"+port)
	default:
		return "literal"
	}
}

func TestGoLeanParseHost(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_URL_PARSE_HOST_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(f)
	t.Setenv("GODEBUG", "goindex=0,urlstrictcolons=1")
	strict := true
	for i := 0; ; i++ {
		var c struct {
			Strict             bool
			Scheme, Host, Want string
		}
		if err := dec.Decode(&c); errors.Is(err, io.EOF) {
			if i == 0 {
				t.Fatal("no parseHost cases")
			}
			t.Logf("%d host cases agree with pinned Go and the component specification", i)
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
		out, err := parseHost(c.Scheme, c.Host)
		goResult := parseHostOutcome(out, err)
		spec := checkHostSpec(strict, c.Scheme, c.Host)
		if goResult != spec || c.Want != spec || err != nil && out != "" {
			t.Fatalf("case %d strict=%t scheme=%q host=%q: Go=%q Lean=%q spec=%q", i, strict, c.Scheme, c.Host, goResult, c.Want, spec)
		}
	}
}
