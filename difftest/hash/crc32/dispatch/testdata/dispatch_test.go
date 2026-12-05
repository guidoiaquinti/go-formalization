package crc32

import (
	"bytes"
	"fmt"
	"math/rand/v2"
	"os"
	"strings"
	"testing"
)

const (
	dispatchPrivateNoInit = iota
	dispatchPrivateInit
	dispatchPublic
	dispatchChecksum
	dispatchChecksumIEEE
	dispatchWrite
	dispatchWriteNil
)

func dispatchBool(value bool) int {
	if value {
		return 1
	}
	return 0
}

// Compute in reflected bit order without consulting a table, selected
// backend or platform-specific implementation.
func dispatchReference(initial, polynomial uint32, data []byte) uint32 {
	word := ^initial
	for _, byte := range data {
		for bit := range 8 {
			feedback := (word ^ uint32(byte>>bit)) & 1
			word = (word >> 1) ^ (polynomial & (0 - feedback))
		}
	}
	return ^word
}

func TestGoLeanCRC32Dispatch(t *testing.T) {
	if updateIEEE != nil || haveCastagnoli.Load() {
		t.Fatal("expected cold IEEE and Castagnoli implementations")
	}
	var rows strings.Builder
	observe := func(mode, id int, polynomial uint32, table *Table, initial uint32, input []byte) {
		t.Helper()
		ieee := updateIEEE != nil
		castagnoli := haveCastagnoli.Load()
		wantReady := ieee || mode == dispatchChecksumIEEE ||
			(id == 1 && (mode == dispatchPrivateInit || mode == dispatchPublic || mode == dispatchChecksum))
		panicExpected := mode == dispatchWriteNil ||
			(id == 0 && len(input) > 0 && mode != dispatchChecksumIEEE) ||
			(id == 1 && !wantReady && (mode == dispatchPrivateNoInit || mode == dispatchWrite))
		start := initial
		if mode == dispatchChecksum || mode == dispatchChecksumIEEE {
			start = 0
		}
		if mode == dispatchChecksumIEEE {
			polynomial = IEEE
		}
		want := dispatchReference(start, polynomial, input)
		if mode == dispatchWrite && panicExpected {
			want = initial
		}
		before := bytes.Clone(input)
		receiver := &digest{crc: initial, tab: table}
		if mode == dispatchWriteNil {
			receiver = nil
		}
		var actual uint32
		var written int
		var writeErr error
		panicked := func() (panicked bool) {
			defer func() { panicked = recover() != nil }()
			switch mode {
			case dispatchPrivateNoInit, dispatchPrivateInit:
				actual = update(initial, table, input, mode == dispatchPrivateInit)
			case dispatchPublic:
				actual = Update(initial, table, input)
			case dispatchChecksum:
				actual = Checksum(input, table)
			case dispatchChecksumIEEE:
				actual = ChecksumIEEE(input)
			case dispatchWrite, dispatchWriteNil:
				written, writeErr = receiver.Write(input)
			}
			return
		}()
		if panicked != panicExpected || (updateIEEE != nil) != wantReady ||
			haveCastagnoli.Load() != castagnoli || !bytes.Equal(input, before) {
			t.Fatalf("mode=%d table=%d length=%d: panic=%t ready=%t, want %t/%t or input/cache mutated",
				mode, id, len(input), panicked, updateIEEE != nil, panicExpected, wantReady)
		}
		if mode == dispatchWrite {
			if receiver.tab != table || receiver.crc != want ||
				(!panicked && (written != len(input) || writeErr != nil)) {
				t.Fatalf("Write table=%d length=%d: state=%#x count=%d err=%v, want state %#x",
					id, len(input), receiver.crc, written, writeErr, want)
			}
		} else if !panicked && actual != want {
			t.Fatalf("mode=%d table=%d length=%d: checksum %#x, want %#x", mode, id, len(input), actual, want)
		}

		fmt.Fprintf(&rows, "%d %d %d %d %d %d", mode, dispatchBool(ieee), dispatchBool(castagnoli), id, polynomial, initial)
		for _, byte := range input {
			fmt.Fprintf(&rows, " %d", byte)
		}
		switch {
		case mode == dispatchWriteNil:
			fmt.Fprintf(&rows, "|panic panic %t\n", wantReady)
		case mode == dispatchWrite && panicked:
			fmt.Fprintf(&rows, "|%d panic %t\n", receiver.crc, wantReady)
		case mode == dispatchWrite:
			fmt.Fprintf(&rows, "|%d %d %t\n", receiver.crc, written, wantReady)
		case panicked:
			fmt.Fprintf(&rows, "|panic %t\n", wantReady)
		default:
			fmt.Fprintf(&rows, "|%d %t\n", actual, wantReady)
		}
	}

	equalIEEE := *IEEETable
	observe(dispatchPrivateNoInit, 1, IEEE, IEEETable, 17, nil)
	observe(dispatchWrite, 1, IEEE, IEEETable, 19, []byte{0xff})
	observe(dispatchPrivateNoInit, 3, IEEE, &equalIEEE, 23, []byte{0xff})
	observe(dispatchChecksumIEEE, 1, IEEE, IEEETable, 29, []byte{0xff})
	observe(dispatchWriteNil, 0, 0, nil, 31, nil)
	castagnoli := MakeTable(Castagnoli)
	equalCastagnoli := *castagnoli
	const custom = Castagnoli ^ 1
	tables := []*Table{nil, IEEETable, castagnoli, &equalIEEE, &equalCastagnoli, simpleMakeTable(custom)}
	polynomials := []uint32{0, IEEE, Castagnoli, IEEE, Castagnoli, custom}

	for id, table := range tables {
		for _, size := range []int{0, 1, 16, 128} {
			data := make([]byte, size)
			for i := range data {
				data[i] = byte(i*113 + i/7 + 0xa5)
			}
			for mode := dispatchPrivateNoInit; mode <= dispatchWrite; mode++ {
				observe(mode, id, polynomials[id], table, 0x01234567, data)
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 17_000 {
			id := random.IntN(len(tables))
			data := make([]byte, random.IntN(25))
			for i := range data {
				data[i] = byte(random.Uint32())
			}
			initial := random.Uint32()
			for mode := dispatchPrivateNoInit; mode <= dispatchWrite; mode++ {
				observe(mode, id, polynomials[id], tables[id], initial, data)
			}
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_CRC32_DISPATCH_ROWS"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
