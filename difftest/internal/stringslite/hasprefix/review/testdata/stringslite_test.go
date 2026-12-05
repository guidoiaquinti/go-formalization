package stringslite_test

import (
	"internal/bytealg"
	"internal/stringslite"
	"strings"
	"testing"
	"unsafe"
)

type result struct {
	text, tail string
	ok         bool
	index      int
}

func TestGoLeanStringsLiteReview(t *testing.T) {
	// Use a needle longer than the native brute-force limit. Repeated
	// candidates with a different second byte exercise the long-search cutover.
	needle := "ab" + strings.Repeat("x", bytealg.MaxLen+1)
	lead := strings.Repeat("a", 257)
	input := lead + needle + needle
	cloneInput := input[256:260]
	clone := stringslite.Clone(cloneInput)
	before, after, found := stringslite.Cut(input, needle)
	cutPrefix, prefixFound := stringslite.CutPrefix("\xff\x00", "\xff")
	cutSuffix, suffixFound := stringslite.CutSuffix("\x00\xff", "\xff")
	tests := []struct {
		name      string
		got, want result
		mutant    result
	}{
		{"Clone", result{text: clone, ok: unsafe.StringData(clone) != unsafe.StringData(cloneInput)},
			result{text: "aabx", ok: true}, result{text: cloneInput}},
		{"Cut", result{text: before, tail: after, ok: found}, result{text: lead, tail: needle, ok: true},
			result{text: input[:strings.LastIndex(input, needle)], ok: true}},
		{"CutPrefix", result{text: cutPrefix, ok: prefixFound}, result{text: "\x00", ok: true},
			result{text: "\xff", ok: true}},
		{"CutSuffix", result{text: cutSuffix, ok: suffixFound}, result{text: "\x00", ok: true},
			result{text: "\xff", ok: true}},
		{"HasPrefix", result{ok: stringslite.HasPrefix("\xff\x00", "\xff")}, result{ok: true},
			result{ok: stringslite.HasSuffix("\xff\x00", "\xff")}},
		{"HasSuffix", result{ok: stringslite.HasSuffix("\x00\xff", "\xff")}, result{ok: true},
			result{ok: stringslite.HasPrefix("\x00\xff", "\xff")}},
		{"Index", result{index: stringslite.Index(input, needle)}, result{index: len(lead)},
			result{index: strings.LastIndex(input, needle)}},
		{"IndexByte", result{index: stringslite.IndexByte("é\xff\xff", 255)}, result{index: 2},
			result{index: strings.LastIndexByte("é\xff\xff", 255)}},
		{"TrimPrefix", result{text: stringslite.TrimPrefix("\xff\xff\x00", "\xff")},
			result{text: "\xff\x00"}, result{text: "\x00"}},
		{"TrimSuffix", result{text: stringslite.TrimSuffix("\x00\xff\xff", "\xff")},
			result{text: "\x00\xff"}, result{text: "\x00"}},
	}
	for _, test := range tests {
		if test.got != test.want {
			t.Errorf("%s returned %+v, want %+v", test.name, test.got, test.want)
		}
		if test.mutant == test.want {
			t.Errorf("%s mutant matched the expected result %+v", test.name, test.want)
		}
	}
	if got := stringslite.Index(lead, needle); got != -1 {
		t.Errorf("Index miss returned %d, want -1", got)
	}
	t.Logf("%d native rows passed and %d mutant outputs differed; long search miss passed", len(tests), len(tests))
}
