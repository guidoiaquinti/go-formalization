package json

import (
	"encoding/json/internal/jsonflags"
	"encoding/json/internal/jsonopts"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanLegacyOptions(t *testing.T) {
	want := strings.Split(os.Getenv("GOLEAN_JSON_LEGACY_OPTIONS"), "\n")
	if len(want) != 2 {
		t.Fatalf("expected two Boolean rows, got %d", len(want))
	}
	factories := []func(bool) Options{
		CallMethodsWithLegacySemantics, FormatByteArrayAsArray, FormatBytesWithLegacySemantics,
		FormatDurationAsNano, MatchCaseSensitiveDelimiter, MergeWithLegacySemantics,
		OmitEmptyWithLegacySemantics, ParseBytesWithLooseRFC4648, ParseTimeWithLooseRFC3339,
		ReportErrorsWithLegacySemantics, StringifyWithLegacySemantics, unmarshalAnyWithRawNumber,
		UnmarshalArrayFromAnyLength,
	}
	for row, enabled := range []bool{false, true} {
		words := make([]string, 0, len(factories)+2)
		for i, factory := range factories {
			option := factory(enabled)
			flags, ok := option.(jsonflags.Bools)
			if !ok {
				t.Fatalf("option %d for %t has unexpected type %T", i, enabled, option)
			}
			words = append(words, strconv.FormatUint(uint64(flags), 10))
		}
		df := DefaultOptionsV1()
		p, ok := df.(*jsonopts.Struct)
		if !ok || p != &jsonopts.DefaultOptionsV1 {
			t.Fatalf("default option did not return its shared pointer: %T", df)
		}
		if p.CoderValues != (jsonopts.CoderValues{}) || p.ArshalValues != (jsonopts.ArshalValues{}) {
			t.Fatal("initialized defaults include unexpected non-boolean values")
		}
		words = append(words, strconv.FormatUint(p.Flags.Presence, 10), strconv.FormatUint(p.Flags.Values, 10))
		if got := strings.Join(words, ":"); got != want[row] {
			t.Fatalf("options for %t: Go %q, Lean %q", enabled, got, want[row])
		}
	}
	t.Log("both Boolean values matched for all 13 option factories, and the initialized defaults match")
}
