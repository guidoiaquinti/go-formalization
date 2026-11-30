package jsonflags

import (
	"encoding/gob"
	"encoding/json/internal"
	"fmt"
	"io"
	"os"
	"testing"
)

func TestGoLeanJSONFlags(t *testing.T) {
	type fixture struct {
		Presence, Values, SourcePresence, SourceValues, Mask uint64
		Want                                                 string
	}
	file, err := os.Open(os.Getenv("GOLEAN_JSON_FLAGS"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	decoder := gob.NewDecoder(file)
	for row := 0; ; row++ {
		var c fixture
		if err := decoder.Decode(&c); err == io.EOF {
			t.Logf("all six pinned JSON flag declarations matched %d rows", row)
			return
		} else if err != nil {
			t.Fatal(err)
		}
		state := Flags{Presence: c.Presence, Values: c.Values}
		source := Flags{Presence: c.SourcePresence, Values: c.SourceValues}
		mask := Bools(c.Mask)
		joined, set, cleared := state, state, state
		mask.JSONOptions(internal.NotForPublicUse{})
		joined.Join(source)
		set.Set(mask)
		cleared.Clear(mask)
		got := fmt.Sprintf("unit|%d:%d|%d:%d|%t|%t|%d:%d", joined.Presence, joined.Values,
			set.Presence, set.Values, state.Get(mask), state.Has(mask), cleared.Presence, cleared.Values)
		if got != c.Want {
			t.Fatalf("row %d %+v: Go = %q, Lean = %q", row, c, got, c.Want)
		}
	}
}
