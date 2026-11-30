package json

import (
	"encoding/json/internal/jsonflags"
	"encoding/json/internal/jsonopts"
	"testing"
)

func TestGoLeanOptionFlagsIndependent(t *testing.T) {
	setters := []struct {
		name   string
		set    func(bool) Options
		mask   jsonflags.Bools
		legacy bool
	}{
		{"stringify", StringifyNumbers, 0x40000, false},
		{"deterministic", Deterministic, 0x80000, true},
		{"nil map", FormatNilMapAsNull, 0x100000, true},
		{"nil slice", FormatNilSliceAsNull, 0x200000, true},
		{"omit zero", OmitZeroStructFields, 0x400000, false},
		{"case insensitive", MatchCaseInsensitiveNames, 0x800000, true},
		{"reject unknown", RejectUnknownMembers, 0x1000000, false},
	}
	defaults, ok := DefaultOptionsV2().(*jsonopts.Struct)
	if !ok || defaults != &jsonopts.DefaultOptionsV2 || DefaultOptionsV2() != defaults ||
		defaults.Flags.Presence != 6596008085030 || defaults.Flags.Values != 0 {
		t.Fatalf("unexpected shared defaults: %#v", defaults)
	}
	for _, s := range setters {
		t.Run(s.name, func(t *testing.T) {
			assert := func(opts Options, value, present bool) {
				t.Helper()
				if got, has := GetOption(opts, s.set); got != value || has != present {
					t.Fatalf("option result (%t,%t), want (%t,%t)", got, has, value, present)
				}
			}
			assert(defaults, false, s.legacy)
			assert(JoinOptions(s.set(true), defaults), !s.legacy, true)
			assert(JoinOptions(defaults, s.set(true)), true, true)
			for _, enabled := range []bool{false, true} {
				opt := s.set(enabled)
				want := s.mask
				if enabled {
					want |= 1
				}
				if got, ok := opt.(jsonflags.Bools); !ok || got != want {
					t.Fatalf("%t: got %T %v, want exact word %#x", enabled, opt, opt, want)
				}
				joined := JoinOptions(s.set(!enabled), opt)
				assert(joined, enabled, true)
				for _, neighbor := range setters {
					if neighbor.mask == s.mask {
						continue
					}
					if value, present := GetOption(joined, neighbor.set); value || present {
						t.Fatalf("%s incorrectly set neighbor %s", s.name, neighbor.name)
					}
				}
			}
		})
	}
}
