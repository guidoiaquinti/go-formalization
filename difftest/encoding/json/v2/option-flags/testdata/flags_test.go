package json

import (
	"encoding/gob"
	"encoding/json/internal/jsonflags"
	"encoding/json/internal/jsonopts"
	"io"
	"os"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanOptionFlags(t *testing.T) {
	defaults, ok := DefaultOptionsV2().(*jsonopts.Struct)
	if !ok || defaults != &jsonopts.DefaultOptionsV2 {
		t.Fatal("DefaultOptionsV2 returned different options")
	}
	empty := *defaults
	empty.Flags = jsonflags.Flags{}
	if !reflect.DeepEqual(empty, jsonopts.Struct{}) {
		t.Fatal("default V2 options unexpectedly set non-boolean fields")
	}
	f, err := os.Open(os.Getenv("GOLEAN_JSONV2_OPTION_FLAGS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(f)
	setters := [7]func(bool) Options{
		StringifyNumbers, Deterministic, FormatNilMapAsNull, FormatNilSliceAsNull,
		OmitZeroStructFields, MatchCaseInsensitiveNames, RejectUnknownMembers,
	}
	for _, enabled := range []bool{false, true} {
		var r struct {
			Enabled bool
			Want    string
		}
		if err := dec.Decode(&r); err != nil || r.Enabled != enabled {
			t.Fatalf("wrong fixture: %v %v", r, err)
		}
		fields := make([]string, 0, len(setters)+2)
		for i, setter := range setters {
			option := setter(enabled)
			code, ok := option.(jsonflags.Bools)
			value, present := GetOption(JoinOptions(setter(!enabled), option), setter)
			if !ok || !present || value != enabled {
				t.Fatalf("setter %d did not set %t", i, enabled)
			}
			fields = append(fields, strconv.FormatUint(uint64(code), 10))
		}
		fields = append(fields, strconv.FormatUint(defaults.Flags.Presence, 10), strconv.FormatUint(defaults.Flags.Values, 10))
		if got := strings.Join(fields, "|"); got != r.Want {
			t.Fatalf("flag %t: Go %q, Lean %q", enabled, got, r.Want)
		}
	}
	if err := dec.Decode(new(any)); err != io.EOF {
		t.Fatalf("unexpected trailing fixtures: %v", err)
	}
}
