package aes

import (
	"bytes"
	"crypto/internal/impl"
	"encoding/gob"
	"math/bits"
	"os"
	"reflect"
	"runtime"
	"slices"
	"testing"
)

type expansionRow struct {
	Key      []byte
	Enc, Dec []uint32
}

func TestGoLeanExpandKeyGeneric(t *testing.T) {
	impl.Select("aes", "")
	defer impl.Reset("aes")
	f, err := os.Open(os.Getenv("GOLEAN_AES_EXPAND_KEY"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows []expansionRow
	if err := gob.NewDecoder(f).Decode(&rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 51009 {
		t.Fatalf("read %d cases, want 51009", len(rows))
	}
	for i, row := range rows {
		wantRounds := len(row.Key)/4 + 6
		direct := blockExpanded{rounds: wantRounds}
		for j := range direct.enc {
			direct.enc[j], direct.dec[j] = 0xdeadbeef, 0xfeedface
		}
		before := direct
		initialized := direct
		initialized.rounds = 7
		key := bytes.Clone(row.Key)
		expandKeyGeneric(&direct, row.Key)
		newBlockExpanded(&initialized, row.Key)
		for _, sample := range []struct {
			name  string
			state *blockExpanded
		}{{"expandKeyGeneric", &direct}, {"newBlockExpanded", &initialized}} {
			n := len(row.Enc)
			state := sample.state
			if !slices.Equal(state.enc[:n], row.Enc) || !slices.Equal(state.dec[:n], row.Dec) {
				t.Fatalf("row %d key %x: %s produced wrong encryption or decryption schedule", i, row.Key, sample.name)
			}
			if state.rounds != wantRounds || !bytes.Equal(row.Key, key) ||
				!slices.Equal(state.enc[n:], before.enc[n:]) || !slices.Equal(state.dec[n:], before.dec[n:]) {
				t.Fatalf("row %d: %s produced wrong rounds or changed key or unused words", i, sample.name)
			}
		}
	}
	checkNewBlockSchedules(t, rows)
}

func checkNewBlockSchedules(t *testing.T, rows []expansionRow) {
	t.Helper()
	switch runtime.GOARCH {
	case "amd64", "arm64":
	default:
		t.Log("expanded newBlock layout checked on amd64 and arm64")
		return
	}
	for _, name := range append([]string{""}, impl.List("aes")...) {
		if !impl.Select("aes", name) {
			continue
		}
		t.Logf("newBlock schedule implementation %q", name)
		for i, row := range rows {
			var block Block
			key := bytes.Clone(row.Key)
			if got := newBlock(&block, key); got != &block || !bytes.Equal(key, row.Key) {
				t.Fatalf("row %d: changed key or returned different destination (%q)", i, name)
			}
			// Block has different layouts on different architectures. Read the
			// embedded array fields on the profiles selected above.
			state := reflect.ValueOf(&block).Elem().FieldByName("blockExpanded")
			if !state.IsValid() || int(state.FieldByName("rounds").Int()) != len(key)/4+6 {
				t.Fatalf("row %d: incorrect round count (%q)", i, name)
			}
			for field, words := range map[string][]uint32{"enc": row.Enc, "dec": row.Dec} {
				actual := state.FieldByName(field)
				for j, expected := range words {
					got := uint32(actual.Index(j).Uint())
					if name != "" {
						got = bits.ReverseBytes32(got)
					}
					if got != expected {
						t.Fatalf("row %d %s[%d]: got %08x, want %08x (%q)", i, field, j, got, expected, name)
					}
				}
				for j := len(words); j < actual.Len(); j++ {
					if actual.Index(j).Uint() != 0 {
						t.Fatalf("row %d %s[%d]: wrote inactive word (%q)", i, field, j, name)
					}
				}
			}
		}
	}
}
