package crc64

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math/bits"
	"math/rand/v2"
	"os"
	"strings"
	"testing"
)

func goLeanTableCRC(table *Table) uint64 {
	if table == nil {
		return 0
	}
	state := ^uint64(0)
	poly := bits.Reverse64(ISO)
	for _, word := range table {
		var buf [8]byte
		binary.BigEndian.PutUint64(buf[:], word)
		for _, b := range buf {
			state ^= uint64(bits.Reverse8(b)) << 56
			for range 8 {
				state = (state << 1) ^ ((0 - (state >> 63)) & poly)
			}
		}
	}
	return ^bits.Reverse64(state)
}

// generatedTableWord expands a compact sample seed without serializing the
// table. Multipliers are odd and the shifts are reversible xor-shifts.
func generatedTableWord(seed uint64, index int) uint64 {
	word := seed + (uint64(index)+1)*0x9e3779b97f4a7c15
	word = (word ^ (word >> 30)) * 0xbf58476d1ce4e5b9
	word = (word ^ (word >> 27)) * 0x94d049bb133111eb
	return word ^ (word >> 31)
}

func TestGoLeanCrc64Binary(t *testing.T) {
	var rows strings.Builder
	tables := []*Table{nil, MakeTable(ISO), MakeTable(ECMA), new(Table)}
	hashes := make([]uint64, len(tables))
	for i, table := range tables {
		hashes[i] = goLeanTableCRC(table)
		if got := tableSum(table); got != hashes[i] {
			t.Fatalf("table %d hash: got %#x want %#x", i, got, hashes[i])
		}
	}
	observe := func(id int, state, incoming uint64, prefix []byte, mode int) {
		table := tables[id]
		d := digest{state, table}
		magic := []byte{'c', 'r', 'c', 2}
		want := binary.BigEndian.AppendUint64(bytes.Clone(magic), hashes[id])
		want = binary.BigEndian.AppendUint64(want, state)
		originalPrefix := bytes.Clone(prefix)
		appended, appendErr := d.AppendBinary(prefix)
		marshaled, marshalErr := d.MarshalBinary()
		if appendErr != nil || marshalErr != nil || !bytes.Equal(marshaled, want) ||
			!bytes.Equal(prefix, originalPrefix) || !bytes.Equal(appended, append(bytes.Clone(originalPrefix), want...)) || d.crc != state || d.tab != table {
			t.Fatalf("table %d state %#x: incorrect binary encoding", id, state)
		}
		payload := binary.BigEndian.AppendUint64(bytes.Clone(magic), hashes[id])
		payload = binary.BigEndian.AppendUint64(payload, incoming)
		wantState := state
		var message string
		switch mode {
		case 0:
			wantState = incoming
		case 1:
			payload[0] ^= 0x80
			payload = payload[:19]
			message = "hash/crc64: invalid hash state identifier"
		case 2:
			payload[4] ^= 0x80
			payload = payload[:19]
			message = "hash/crc64: invalid hash state size"
		case 3:
			payload[4] ^= 0x80
			message = "hash/crc64: tables do not match"
		}
		err := d.UnmarshalBinary(payload)
		if (err != nil) != (mode != 0) || (err != nil && err.Error() != message) ||
			d.crc != wantState || d.tab != table {
			t.Fatalf("table %d unmarshal %x: got (%#x,%v), want (%#x,%q)", id, payload, d.crc, err, wantState, message)
		}
		fmt.Fprintf(&rows, "1 %d %d %d", id, state, len(originalPrefix))
		for _, data := range [][]byte{originalPrefix, payload} {
			for _, b := range data {
				fmt.Fprintf(&rows, " %d", b)
			}
		}
		fmt.Fprintf(&rows, "|%d false", hashes[id])
		for _, b := range appended {
			fmt.Fprintf(&rows, " %d", b)
		}
		fmt.Fprint(&rows, " / false")
		for _, b := range marshaled {
			fmt.Fprintf(&rows, " %d", b)
		}
		fmt.Fprintf(&rows, " / %d %d\n", mode, d.crc)
	}
	for i := range tables {
		observe(i, ^uint64(0), 0, nil, i)
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for j := range 17000 {
			id := random.IntN(len(tables))
			length := j % 9
			prefix := make([]byte, length, length+j%2*20)
			for k := range prefix {
				prefix[k] = byte(random.Uint32())
			}
			observe(id, random.Uint64(), random.Uint64(), prefix, j%4)
		}
		for range 8 {
			var table Table
			rows.WriteString("0")
			for i := range table {
				table[i] = random.Uint64()
				fmt.Fprintf(&rows, " %d", table[i])
			}
			got := tableSum(&table)
			if want := goLeanTableCRC(&table); got != want {
				t.Fatalf("arbitrary table: got %#x want %#x", got, want)
			}
			fmt.Fprintf(&rows, "|%d\n", got)
		}
	}
	// Distinct seed words give distinct first entries, and therefore distinct tables.
	seen := make(map[uint64]bool)
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 1))
		for range 17_000 {
			id := random.Uint64()
			for seen[id] {
				id = random.Uint64()
			}
			seen[id] = true
			var table Table
			for i := range table {
				table[i] = generatedTableWord(id, i)
			}
			got := tableSum(&table)
			if want := goLeanTableCRC(&table); got != want {
				t.Fatalf("generated table %#x: got %#x want %#x", id, got, want)
			}
			fmt.Fprintf(&rows, "2 %d|%d\n", id, got)
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_CRC64_BINARY_ROWS"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
