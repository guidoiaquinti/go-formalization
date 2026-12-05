package path_test

import (
	"path"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestGoLeanPathChunkControl(t *testing.T) {
	t.Run("scanChunk", func(t *testing.T) {
		cases := []struct {
			pattern     string
			star        bool
			chunk, rest string
		}{
			{"", false, "", ""},
			{"***", true, "", ""},
			{"**literal**end", true, "literal", "**end"},
			{"**a\\**z", true, "a\\*", "*z"},
			{"[a*]*z", false, "[a*]", "*z"},
			{"[a\\]*x]*z", false, "[a\\]*x]", "*z"},
			{"[a*b", false, "[a*b", ""},
			{"[]*z", false, "[]", "*z"},
			{"raw\\", false, "raw\\", ""},
		}
		failures := 0
		for _, test := range cases {
			star, chunk, rest := path.GoLeanScanChunk(test.pattern)
			if star != test.star || chunk != test.chunk || rest != test.rest {
				t.Fatalf("scanChunk(%q)=(%t,%q,%q), want (%t,%q,%q)",
					test.pattern, star, chunk, rest, test.star, test.chunk, test.rest)
			}
			// A byte search without bracket or escape state splits every star.
			unstarred := strings.TrimLeft(test.pattern, "*")
			if i := strings.IndexByte(unstarred, '*'); i >= 0 &&
				(unstarred[:i] != test.chunk || unstarred[i:] != test.rest) {
				failures++
			}
		}
		if failures != 4 {
			t.Fatalf("splitting every interior star failed %d cases, want 4", failures)
		}
		t.Logf("%d scan cases passed; ignoring escape and bracket state failed %d", len(cases), failures)
	})
	t.Run("getEsc", func(t *testing.T) {
		cases := []struct {
			input string
			value rune
			rest  string
			err   error
		}{
			{"", 0, "", path.ErrBadPattern},
			{"-tail", 0, "", path.ErrBadPattern},
			{"]tail", 0, "", path.ErrBadPattern},
			{"\\", 0, "", path.ErrBadPattern},
			{"\\-tail", '-', "tail", nil},
			{"\\]tail", ']', "tail", nil},
			{"é]", 'é', "]", nil},
			{"\\é]", 'é', "]", nil},
			{"\uFFFD]", utf8.RuneError, "]", nil},
			{"\xff]", utf8.RuneError, "]", path.ErrBadPattern},
			{"é", 'é', "", path.ErrBadPattern},
			{"\\]", ']', "", path.ErrBadPattern},
		}
		rejectReplacement := 0
		allowExhaustedTail := 0
		for _, test := range cases {
			value, rest, err := path.GoLeanGetEsc(test.input)
			if value != test.value || rest != test.rest || err != test.err {
				t.Fatalf("getEsc(%q)=(%U,%q,%v), want (%U,%q,%v)",
					test.input, value, rest, err, test.value, test.rest, test.err)
			}
			if value == utf8.RuneError && test.err == nil {
				rejectReplacement++
			}
			// A parser that skips the remaining-input requirement would
			// accept a complete, decodable rune at the end of the chunk.
			if value != 0 && value != utf8.RuneError && rest == "" && test.err != nil {
				allowExhaustedTail++
			}
		}
		if rejectReplacement != 1 || allowExhaustedTail != 2 {
			t.Fatalf("mutant failure counts: rejecting U+FFFD=%d, accepting empty tail=%d",
				rejectReplacement, allowExhaustedTail)
		}
		t.Logf("%d escape cases passed; rejecting U+FFFD failed one and accepting exhausted tails failed two", len(cases))
	})
}
