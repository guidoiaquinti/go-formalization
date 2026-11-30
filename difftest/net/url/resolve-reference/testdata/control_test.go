package url

import (
	"runtime"
	"testing"
)

type referenceReviewInput struct {
	base, ref *URL
	parse     bool
	raw       string
}

func reviewReference(c referenceReviewInput) (*URL, error) {
	if c.parse {
		return c.base.Parse(c.raw)
	}
	return c.base.ResolveReference(c.ref), nil
}

func TestGoLeanReferenceReview(t *testing.T) {
	user := User("base")
	base := URL{Scheme: "https", Host: "example.invalid", User: user, Path: "/docs/start",
		RawQuery: "k=v", Fragment: "old", RawFragment: "%6Fld"}
	absolute := URL{Scheme: "http", Host: "other.invalid", Path: "/a/b/.."}
	opaque := URL{Scheme: "x", Opaque: "old", Path: "/ignored"}
	what := []struct {
		input referenceReviewInput
		want  URL
		panic bool
		err   string
		raw   string
	}{
		{input: referenceReviewInput{base: &base, ref: &URL{}}, want: base},
		{input: referenceReviewInput{base: &base, ref: &URL{ForceQuery: true}},
			want: URL{Scheme: "https", Host: "example.invalid", User: user, Path: "/docs/start", ForceQuery: true}},
		{input: referenceReviewInput{base: &base, ref: &URL{Fragment: "new"}},
			want: URL{Scheme: "https", Host: "example.invalid", User: user, Path: "/docs/start", RawQuery: "k=v", Fragment: "new"}},
		{input: referenceReviewInput{ref: &absolute}, want: URL{Scheme: "http", Host: "other.invalid", Path: "/a/"}},
		{input: referenceReviewInput{base: &opaque, ref: &URL{RawPath: "/kept"}},
			want: URL{Scheme: "x", Opaque: "old", RawPath: "/kept"}},
		{input: referenceReviewInput{base: &base}, panic: true},
		{input: referenceReviewInput{ref: &URL{Path: "relative"}}, panic: true},
		{input: referenceReviewInput{base: &base, parse: true, raw: "../b"},
			want: URL{Scheme: "https", Host: "example.invalid", User: user, Path: "/b"}},
		{input: referenceReviewInput{parse: true, raw: "http://other.invalid/a"},
			want: URL{Scheme: "http", Host: "other.invalid", Path: "/a"}},
		{input: referenceReviewInput{parse: true, raw: ":#%"}, err: "missing protocol scheme", raw: ":"},
		{input: referenceReviewInput{parse: true, raw: "relative"}, panic: true},
	}
	type resolve func(referenceReviewInput) (*URL, error)
	implementations := []struct {
		name string
		run  resolve
		want int
	}{
		{"Go", reviewReference, 0},
		{"skip base query and fragment inheritance", func(c referenceReviewInput) (*URL, error) {
			out, err := reviewReference(c)
			if !c.parse && c.base != nil && c.ref != nil && c.ref.Path == "" &&
				c.ref.Scheme == "" && c.ref.Host == "" && c.ref.Opaque == "" && !c.ref.ForceQuery && c.ref.RawQuery == "" {
				out.RawQuery, out.Fragment, out.RawFragment = c.ref.RawQuery, c.ref.Fragment, c.ref.RawFragment
			}
			return out, err
		}, 2},
		{"read the base scheme before testing the reference scheme", func(c referenceReviewInput) (*URL, error) {
			if !c.parse {
				_ = c.base.Scheme
			}
			return reviewReference(c)
		}, 1},
		{"return the base object for an empty reference", func(c referenceReviewInput) (*URL, error) {
			if !c.parse && c.base != nil && c.ref != nil && *c.ref == (URL{}) {
				return c.base, nil
			}
			return reviewReference(c)
		}, 1},
		{"return the parsed reference without resolution", func(c referenceReviewInput) (*URL, error) {
			if c.parse {
				return Parse(c.raw)
			}
			return reviewReference(c)
		}, 2},
		{"read the base before parsing", func(c referenceReviewInput) (*URL, error) {
			if c.parse {
				_ = c.base.Scheme
			}
			return reviewReference(c)
		}, 2},
	}
	for _, impl := range implementations {
		failures := 0
		for i, c := range what {
			input := c.input
			var oldBase, oldRef URL
			if input.base != nil {
				oldBase = *input.base
			}
			if input.ref != nil {
				oldRef = *input.ref
			}
			out, err, fault := captureReference(impl.run, input)
			matches := false
			switch {
			case c.panic:
				e, ok := fault.(runtime.Error)
				matches = ok && e.Error() == "runtime error: invalid memory address or nil pointer dereference"
			case c.err != "":
				e, ok := err.(*Error)
				matches = fault == nil && out == nil && ok && e.Op == "parse" && e.URL == c.raw &&
					e.Err != nil && e.Err.Error() == c.err
			default:
				matches = fault == nil && err == nil && out != nil && out != input.base && out != input.ref && *out == c.want
			}
			if !matches || input.base != nil && *input.base != oldBase || input.ref != nil && *input.ref != oldRef {
				t.Logf("%s: fixture %d got %+v, error %v, panic %v", impl.name, i, out, err, fault)
				failures++
			}
		}
		t.Logf("%s disagreed on %d of %d fixtures", impl.name, failures, len(what))
		if failures != impl.want {
			t.Errorf("%s: got %d mismatches, want %d", impl.name, failures, impl.want)
		}
	}
}

func captureReference(run func(referenceReviewInput) (*URL, error), input referenceReviewInput) (out *URL, err error, fault any) {
	defer func() { fault = recover() }()
	out, err = run(input)
	return
}
