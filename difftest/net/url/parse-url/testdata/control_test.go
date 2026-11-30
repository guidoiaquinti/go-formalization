package url

import (
	"strings"
	"testing"
)

type urlParserEntry int

const (
	coreReference urlParserEntry = iota
	coreRequest
	publicReference
	publicRequest
)

func reviewURLParse(entry urlParserEntry, raw string) (*URL, error) {
	switch entry {
	case coreReference:
		return parse(raw, false)
	case coreRequest:
		return parse(raw, true)
	case publicReference:
		return Parse(raw)
	default:
		return ParseRequestURI(raw)
	}
}

func TestGoLeanURLParserReview(t *testing.T) {
	fixtures := []struct {
		entry      urlParserEntry
		input      string
		want       URL
		message    string
		escape     EscapeError
		errorInput string
	}{
		{entry: coreReference, input: "*", want: URL{Path: "*"}},
		{entry: coreReference, input: "/a\x7f", message: "net/url: invalid control character in URL"},
		{entry: coreReference, input: "HTTP:/a?", want: URL{Scheme: "http", Path: "/a", ForceQuery: true, OmitHost: true}},
		{entry: coreReference, input: "http:///a?", want: URL{Scheme: "http", Path: "/a", ForceQuery: true}},
		{entry: coreReference, input: "urn:x?y?", want: URL{Scheme: "urn", Opaque: "x", RawQuery: "y?"}},
		{entry: coreReference, input: "///a", want: URL{Path: "///a"}},
		{entry: coreRequest, input: "", message: "empty url"},
		{entry: coreRequest, input: "relative", message: "invalid URI for request"},
		{entry: coreRequest, input: "//host/p", want: URL{Path: "//host/p"}},
		{entry: publicReference, input: "/x#y#z", want: URL{Path: "/x", Fragment: "y#z", RawFragment: "y#z"}},
		{entry: publicReference, input: ":#%", message: "missing protocol scheme", errorInput: ":"},
		{entry: publicReference, input: "/#%", escape: EscapeError("%"), errorInput: "/#%"},
		{entry: publicRequest, input: "/#x", want: URL{Path: "/#x", RawPath: "/#x"}},
		{entry: publicRequest, input: "relative", message: "invalid URI for request", errorInput: "relative"},
		{entry: publicRequest, input: "", message: "empty url"},
		{entry: publicRequest, input: "/bad%#x", escape: EscapeError("%#x"), errorInput: "/bad%#x"},
	}
	type parser func(urlParserEntry, string) (*URL, error)
	implementations := []struct {
		name string
		run  parser
		want int
	}{
		{"Go", reviewURLParse, 0},
		{"skip control byte rejection", func(entry urlParserEntry, raw string) (*URL, error) {
			if entry == coreReference {
				raw = strings.ReplaceAll(raw, "\x7f", "")
			}
			return reviewURLParse(entry, raw)
		}, 1},
		{"use reference mode for core requests", func(entry urlParserEntry, raw string) (*URL, error) {
			if entry == coreRequest {
				entry = coreReference
			}
			return reviewURLParse(entry, raw)
		}, 3},
		{"wrap reference errors with the full input", func(entry urlParserEntry, raw string) (*URL, error) {
			u, err := reviewURLParse(entry, raw)
			if e, ok := err.(*Error); entry == publicReference && ok {
				err = &Error{Op: e.Op, URL: raw, Err: e.Err}
			}
			return u, err
		}, 1},
		{"treat request hashes as fragment delimiters", func(entry urlParserEntry, raw string) (*URL, error) {
			if entry == publicRequest {
				head, _, _ := strings.Cut(raw, "#")
				return ParseRequestURI(head)
			}
			return reviewURLParse(entry, raw)
		}, 2},
	}
	for _, impl := range implementations {
		failures := 0
		for _, c := range fixtures {
			u, err := impl.run(c.entry, c.input)
			matches := false
			if c.message == "" && c.escape == "" {
				matches = err == nil && u != nil && *u == c.want
			} else {
				wrapped := c.entry == publicReference || c.entry == publicRequest
				matchingType := true
				if wrapped {
					e, ok := err.(*Error)
					matchingType = ok && e.Op == "parse" && e.URL == c.errorInput
					if matchingType {
						err = e.Err
					}
				}
				if c.escape != "" {
					matches = matchingType && u == nil && err == c.escape
				} else {
					matches = matchingType && u == nil && err != nil && err.Error() == c.message
				}
			}
			if !matches {
				t.Logf("%s: entry=%d input=%q returned %+v and %v", impl.name, c.entry, c.input, u, err)
				failures++
			}
		}
		t.Logf("%s disagreed on %d of %d fixtures", impl.name, failures, len(fixtures))
		if failures != impl.want {
			t.Errorf("%s: got %d mismatches, want %d", impl.name, failures, impl.want)
		}
	}
}
