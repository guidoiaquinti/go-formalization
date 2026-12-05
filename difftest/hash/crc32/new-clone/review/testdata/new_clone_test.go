package crc32

import "testing"

func TestGoLeanCRC32NewCloneControl(t *testing.T) {
	if updateIEEE != nil {
		t.Fatal("expected cold IEEE state")
	}
	equalCopy := *IEEETable
	state := New(&equalCopy).(*digest)
	if state.crc != 0 || state.tab != &equalCopy || updateIEEE != nil {
		t.Fatal("equal table contents must neither replace the input pointer nor initialize IEEE")
	}
	state.crc = 0xff00aabb
	coldClone, err := state.Clone()
	cold, ok := coldClone.(*digest)
	if err != nil || !ok || cold == nil || cold == state ||
		cold.crc != state.crc || cold.tab != &equalCopy || updateIEEE != nil {
		t.Fatal("Clone of a non-IEEE digest must preserve state and keep IEEE cold")
	}
	first := NewIEEE().(*digest)
	second := NewIEEE().(*digest)
	if first == second || first.crc != 0 || second.crc != 0 ||
		first.tab != IEEETable || second.tab != IEEETable || updateIEEE == nil {
		t.Fatal("NewIEEE must initialize the shared IEEE implementation and create independent digests")
	}
	first.crc = 0x89abcdef
	cloner, err := first.Clone()
	copied, ok := cloner.(*digest)
	if err != nil || !ok || copied == nil || copied == first || copied.crc != first.crc || copied.tab != IEEETable {
		t.Fatal("Clone must retain the current word and table pointer without aliasing the receiver")
	}
	copied.Reset()
	if first.crc != 0x89abcdef || second.crc != 0 {
		t.Fatal("resetting the clone changed a constructor result")
	}
}
