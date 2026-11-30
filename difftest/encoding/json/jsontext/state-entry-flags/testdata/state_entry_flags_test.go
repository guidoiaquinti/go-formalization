package jsontext

import (
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"testing"
)

type stateEntryFixture struct {
	Entry uint64
	Kind  byte
	Want  string
}

func TestGoLeanStateEntryFlags(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_JSONTEXT_STATE_ENTRY_FLAGS"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	decoder := gob.NewDecoder(file)
	for {
		var c stateEntryFixture
		if err := decoder.Decode(&c); err != nil {
			if err == io.EOF {
				return
			}
			t.Fatal(err)
		}

		entry := stateEntry(c.Entry)
		incremented, decremented, disabled, invalid := entry, entry, entry, entry
		incremented.Increment()
		decremented.decrement()
		disabled.DisableNamespace()
		invalid.invalidateNamespace()
		got := fmt.Sprintf("%t %t %t %d %t %t %t %t %t %d %d %d %d",
			entry.isArray(), entry.isActiveNamespace(), entry.isValidNamespace(),
			entry.Length(), entry.isObject(), entry.NeedObjectName(), entry.needObjectValue(),
			entry.needImplicitColon(), entry.needImplicitComma(Kind(c.Kind)),
			incremented, decremented, disabled, invalid)
		if got != c.Want {
			t.Fatalf("case %+v: Go got %q", c, got)
		}
	}
}
