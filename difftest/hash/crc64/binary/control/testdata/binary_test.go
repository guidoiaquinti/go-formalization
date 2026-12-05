package crc64

import (
	"bytes"
	"encoding/binary"
	"testing"
)

func TestGoLeanCRC64BinaryControl(t *testing.T) {
	table := &Table{
		0:   0x0123456789abcdef,
		87:  0xff00a5001122338a,
		255: 0x1020304050607080,
	}
	const (
		checksum     uint64 = 0x9b913c8d83464217
		littleEndian uint64 = 0x646968caeedbf1eb
		state        uint64 = 0x0123456789abcdef
	)
	t.Run("tableSum", func(t *testing.T) {
		// Golden values from reflected bit-by-bit ISO division over all
		// 256 words, serialized in forward index order.
		if got := tableSum(nil); got != 0 {
			t.Fatalf("tableSum(nil) = %#x, want 0", got)
		}
		if got := tableSum(table); got != checksum || got == littleEndian {
			t.Fatalf("tableSum(custom) = %#x, want %#x; little-endian gives %#x", got, checksum, littleEndian)
		}
	})
	const frame = "crc\x02\x9b\x91\x3c\x8d\x83\x46\x42\x17\x01\x23\x45\x67\x89\xab\xcd\xef"
	t.Run("AppendBinary and MarshalBinary", func(t *testing.T) {
		for _, test := range []struct {
			table *Table
			frame string
		}{
			{table, frame},
			{nil, "crc\x02\x00\x00\x00\x00\x00\x00\x00\x00\x01\x23\x45\x67\x89\xab\xcd\xef"},
		} {
			receiver := digest{crc: state, tab: test.table}
			prefix := make([]byte, 3, 32)
			copy(prefix, "\x00\xffz")
			appended, appendErr := receiver.AppendBinary(prefix)
			marshaled, marshalErr := receiver.MarshalBinary()
			if appendErr != nil || marshalErr != nil ||
				string(appended) != "\x00\xffz"+test.frame || string(marshaled) != test.frame ||
				string(prefix) != "\x00\xffz" || receiver.crc != state || receiver.tab != test.table {
				t.Fatalf("binary encoding changed prefix/receiver or framing: AppendBinary=(%x,%v), MarshalBinary=(%x,%v)",
					appended, appendErr, marshaled, marshalErr)
			}
		}
	})
	t.Run("UnmarshalBinary", func(t *testing.T) {
		const initial uint64 = 0xffeeddccbbaa9988
		different := bytes.Clone([]byte(frame))
		different[4] ^= 0x80
		wrongMarker := bytes.Clone(different)
		wrongMarker[3] = 3
		extended := append(bytes.Clone(different), 0)
		twin := *table
		for _, test := range []struct {
			name, wantErr string
			data          []byte
			wantCRC       uint64
		}{
			{"no marker", "hash/crc64: invalid hash state identifier", []byte("crc"), initial},
			{"marker before size and table", "hash/crc64: invalid hash state identifier", wrongMarker[:19], initial},
			{"size before table", "hash/crc64: invalid hash state size", different[:19], initial},
			{"reject extra bytes before table", "hash/crc64: invalid hash state size", extended, initial},
			{"table before assignment", "hash/crc64: tables do not match", different, initial},
			{"same contents in distinct table object", "", []byte(frame), state},
		} {
			receiver := digest{crc: initial, tab: &twin}
			err := receiver.UnmarshalBinary(test.data)
			if (err == nil) != (test.wantErr == "") || (err != nil && err.Error() != test.wantErr) ||
				receiver.crc != test.wantCRC || receiver.tab != &twin {
				t.Fatalf("%s: crc=%#x err=%v table retained=%t; want crc=%#x err=%q",
					test.name, receiver.crc, err, receiver.tab == &twin, test.wantCRC, test.wantErr)
			}
		}
		if wrong := binary.LittleEndian.Uint64([]byte(frame[12:])); wrong == state {
			t.Fatal("little-endian state decode unexpectedly matched the accepted frame")
		}
	})
}
