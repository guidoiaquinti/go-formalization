package ir

import (
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"testing"
)

type goLeanNameFields struct {
	Op     uint8
	Offset int64
	Flags  uint16
}
type goLeanNameFixture struct {
	Before, Replacement goLeanNameFields
	Tag                 int
	Want                string
}

func TestGoLeanNameFields(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_IR_NAME_FIELDS"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	d := gob.NewDecoder(file)
	for i := 0; ; i++ {
		var r goLeanNameFixture
		if err := d.Decode(&r); err != nil {
			if err == io.EOF && i > 0 {
				t.Logf("%d pinned name metadata rows", i)
				return
			}
			t.Fatal(err)
		}
		initial := Name{BuiltinOp: Op(r.Before.Op), Offset_: r.Before.Offset, pragma: PragmaFlag(r.Before.Flags)}
		initial.op = OTYPE
		first, second := initial, initial
		candidates := []*Name{nil, &first, &second}
		tag := -1
		for key, candidate := range candidates {
			if candidate == candidates[r.Tag].Name() {
				tag = key
				break
			}
		}
		wire := func(n *Name) string {
			if n.op != OTYPE {
				t.Fatal("metadata update changed node operation")
			}
			return fmt.Sprintf("%d:%d:%d", uint8(n.BuiltinOp), n.Offset_, uint16(n.pragma))
		}
		read := fmt.Sprintf("%d:%d:%d", uint8(first.SubOp()), first.FrameOffset(), uint16(first.Pragma()))
		if wire(&first) != wire(&initial) {
			t.Fatal("metadata getter changed stored values")
		}
		updatedOp, updatedOffset, updatedFlags := initial, initial, initial
		updatedOp.SetSubOp(Op(r.Replacement.Op))
		updatedOffset.SetFrameOffset(r.Replacement.Offset)
		updatedFlags.SetPragma(PragmaFlag(r.Replacement.Flags))
		got := fmt.Sprintf("%d/%s/%s/%s/%s", tag, read, wire(&updatedOp), wire(&updatedOffset), wire(&updatedFlags))
		if got != r.Want {
			t.Fatalf("row %d got %q, want %q", i, got, r.Want)
		}
	}
}
