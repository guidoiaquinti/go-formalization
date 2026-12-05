package crc32

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math/rand/v2"
	"os"
	"strings"
	"testing"
)

func binaryTableHash(table *Table) uint32 {
	if table == nil {
		return 0
	}
	state := ^uint32(0)
	for _, word := range table {
		for _, shift := range []uint{24, 16, 8, 0} {
			state ^= uint32(byte(word >> shift))
			for range 8 {
				state = (state >> 1) ^ ((0 - state&1) & IEEE)
			}
		}
	}
	return ^state
}

func binaryFrame(tableHash, crc uint32) []byte {
	frame := binary.BigEndian.AppendUint32([]byte{'c', 'r', 'c', 1}, tableHash)
	return binary.BigEndian.AppendUint32(frame, crc)
}

func TestGoLeanCRC32Binary(t *testing.T) {
	var rows strings.Builder
	tables := []*Table{nil, IEEETable, MakeTable(Castagnoli), MakeTable(Koopman)}
	var hashes [4]uint32
	for i, table := range tables {
		hashes[i] = binaryTableHash(table)
	}
	writeBytes := func(data []byte) {
		for _, b := range data {
			fmt.Fprintf(&rows, " %d", b)
		}
	}
	observe := func(id int, original, incoming uint32, prefix []byte, mode int) {
		t.Helper()
		d := digest{crc: original, tab: tables[id]}
		saved := bytes.Clone(prefix)
		want := binaryFrame(hashes[id], original)
		appended, appendErr := d.AppendBinary(prefix)
		marshaled, marshalErr := d.MarshalBinary()
		if appendErr != nil || marshalErr != nil || !bytes.Equal(marshaled, want) ||
			!bytes.Equal(prefix, saved) || !bytes.Equal(appended, append(bytes.Clone(saved), want...)) ||
			d.crc != original || d.tab != tables[id] {
			t.Fatalf("incorrect binary framing with table %d and CRC %#x", id, original)
		}
		payload := binaryFrame(hashes[id], incoming)
		wantCRC, message := original, ""
		switch mode {
		case 0:
			wantCRC = incoming
		case 1:
			payload[0] ^= 0x80
			payload = payload[:11]
			message = "hash/crc32: invalid hash state identifier"
		case 2:
			payload[4] ^= 0x80
			payload = payload[:11]
			message = "hash/crc32: invalid hash state size"
		case 3:
			payload[4] ^= 0x80
			message = "hash/crc32: tables do not match"
		}
		savedPayload := bytes.Clone(payload)
		err := d.UnmarshalBinary(payload)
		if (err != nil) != (mode != 0) || err != nil && err.Error() != message ||
			d.crc != wantCRC || d.tab != tables[id] || !bytes.Equal(payload, savedPayload) {
			t.Fatalf("mode %d, input %x: CRC=%#x err=%v, want CRC=%#x err=%q", mode, payload, d.crc, err, wantCRC, message)
		}
		fmt.Fprintf(&rows, "%d %d %d", original, hashes[id], len(saved))
		writeBytes(saved)
		writeBytes(savedPayload)
		rows.WriteString("|false")
		writeBytes(appended)
		rows.WriteString(" / false")
		writeBytes(marshaled)
		fmt.Fprintf(&rows, " / %d %d\n", mode, d.crc)
	}
	for i := range tables {
		observe(i, ^uint32(0), 0, nil, i)
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for i := range 17_000 {
			length := i % 9
			prefix := make([]byte, length, length+i%2*12)
			for j := range prefix {
				prefix[j] = byte(random.Uint32())
			}
			observe(random.IntN(len(tables)), random.Uint32(), random.Uint32(), prefix, i%4)
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_CRC32_BINARY_ROWS"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
