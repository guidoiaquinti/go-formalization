package crc32

import "testing"

func TestGoLeanCRC32ColdChecksumControl(t *testing.T) {
	if updateIEEE != nil {
		t.Fatal("expected cold IEEE implementation")
	}
	if got := Checksum([]byte("123456789"), IEEETable); got != 0xcbf43926 || updateIEEE == nil {
		t.Fatalf("Checksum must initialize IEEE with the canonical result, got %#x", got)
	}
}

func TestGoLeanCRC32ColdPrivateControl(t *testing.T) {
	if updateIEEE != nil {
		t.Fatal("expected cold IEEE implementation")
	}
	if got := update(0, IEEETable, []byte("123456789"), true); got != 0xcbf43926 || updateIEEE == nil {
		t.Fatalf("private update with initialization requested must initialize IEEE, got %#x", got)
	}
}

func TestGoLeanCRC32ColdUpdateControl(t *testing.T) {
	if updateIEEE != nil || haveCastagnoli.Load() {
		t.Fatal("expected cold dispatch state")
	}
	const initial uint32 = 0x01234567
	cold := &digest{crc: initial, tab: IEEETable}
	func() {
		defer func() {
			if recover() == nil || cold.crc != initial || cold.tab != IEEETable || updateIEEE != nil {
				t.Error("raw cold Write must panic before changing the digest or IEEE state")
			}
		}()
		cold.Write([]byte("x"))
	}()

	input := []byte("123456789")
	if got := Update(0, IEEETable, input); got != 0xcbf43926 || updateIEEE == nil {
		t.Fatalf("Update must initialize IEEE with the canonical result, got %#x", got)
	}

	castTable := MakeTable(Castagnoli)
	copiedIEEE := *IEEETable
	copiedCast := *castTable
	baseIEEE, baseCast := updateIEEE, updateCastagnoli
	var ieeeCalls, castCalls int
	updateIEEE = func(word uint32, data []byte) uint32 {
		ieeeCalls++
		return baseIEEE(word, data)
	}
	updateCastagnoli = func(word uint32, data []byte) uint32 {
		castCalls++
		return baseCast(word, data)
	}
	defer func() { updateIEEE, updateCastagnoli = baseIEEE, baseCast }()

	if got := ChecksumIEEE(input); got != 0xcbf43926 || ieeeCalls != 1 || castCalls != 0 {
		t.Fatal("ChecksumIEEE must invoke only the IEEE backend")
	}
	for _, test := range []struct {
		table *Table
		word  uint32
		ieee  int
		cast  int
	}{
		{IEEETable, 0xcbf43926, 1, 0},
		{&copiedIEEE, 0xcbf43926, 0, 0},
		{castTable, 0xe3069283, 0, 1},
		{&copiedCast, 0xe3069283, 0, 0},
	} {
		operations := []struct {
			name string
			call func() uint32
		}{
			{"update false", func() uint32 { return update(0, test.table, input, false) }},
			{"update true", func() uint32 { return update(0, test.table, input, true) }},
			{"Update", func() uint32 { return Update(0, test.table, input) }},
			{"Checksum", func() uint32 { return Checksum(input, test.table) }},
		}
		for _, operation := range operations {
			ieeeCalls, castCalls = 0, 0
			if word := operation.call(); word != test.word || ieeeCalls != test.ieee || castCalls != test.cast {
				t.Fatalf("%s crc=%#x, IEEE/Castagnoli calls %d/%d; want crc=%#x, calls %d/%d",
					operation.name, word, ieeeCalls, castCalls, test.word, test.ieee, test.cast)
			}
		}

		ieeeCalls, castCalls = 0, 0
		receiver := &digest{tab: test.table}
		count, err := receiver.Write(input)
		if count != len(input) || err != nil || receiver.crc != test.word ||
			receiver.tab != test.table || ieeeCalls != test.ieee || castCalls != test.cast {
			t.Fatalf("Write=%d,%v crc=%#x, IEEE/Castagnoli calls %d/%d; want crc=%#x, calls %d/%d",
				count, err, receiver.crc, ieeeCalls, castCalls, test.word, test.ieee, test.cast)
		}
	}
}
