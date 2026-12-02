package des

import (
	"bytes"
	"encoding/binary"
	"encoding/gob"
	"os"
	"strconv"
	"strings"
	"testing"
)

func tripleSchedule(seed uint64) desCipher {
	var c desCipher
	for i := range c.subkeys {
		c.subkeys[i] = seed ^ (uint64(i) * 0x9e3779b97f4a7c15)
	}
	return c
}

func tripleMethodPanic(operation func([]byte, []byte), dst, src []byte) (raised any) {
	defer func() { raised = recover() }()
	operation(dst, src)
	return nil
}

func checkTripleValidation(t *testing.T, name string, operation func([]byte, []byte)) {
	t.Helper()
	storage := bytes.Repeat([]byte{0xa5}, 9)
	for _, profile := range []struct {
		dst, src []byte
		want     string
	}{
		{storage[1:1], storage[:7], "crypto/des: input not full block"},
		{storage[1:8], storage[:8], "crypto/des: output not full block"},
		{storage[1:9], storage[:8], "crypto/des: invalid buffer overlap"},
	} {
		before := bytes.Clone(storage)
		if got := tripleMethodPanic(operation, profile.dst, profile.src); got != profile.want || !bytes.Equal(storage, before) {
			t.Fatalf("%s validation: got %v, want %q without mutation", name, got, profile.want)
		}
	}
}

func checkTripleMethod(t *testing.T, row int, name string, operation func([]byte, []byte), src, want []byte, model string) {
	t.Helper()
	source := bytes.Clone(src)
	dst := bytes.Repeat([]byte{0xa5}, 9)
	operation(dst, src)
	if !bytes.Equal(dst[:8], want) || dst[8] != 0xa5 || !bytes.Equal(src, source) ||
		strconv.FormatUint(binary.BigEndian.Uint64(dst), 10) != model {
		t.Fatalf("row %d: %s Go %x, Lean %s, composed DES %x, or unexpected mutation", row, name, dst[:8], model, want)
	}
	copy(dst, src)
	operation(dst, dst)
	if !bytes.Equal(dst[:8], want) || dst[8] != 0xa5 {
		t.Fatalf("row %d: incorrect in-place %s result", row, name)
	}
}

func TestGoLeanTripleEncrypt(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_DES_TRIPLE_ENCRYPT"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows []struct {
		Word  uint64
		Seeds [3]uint64
		Model string
	}
	if err := gob.NewDecoder(f).Decode(&rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 51065 {
		t.Fatalf("got %d profiles, want 51065", len(rows))
	}
	feistelBoxOnce.Do(initFeistelBox)
	block := new(tripleDESCipher)
	checkTripleValidation(t, "Encrypt", block.Encrypt)
	checkTripleValidation(t, "Decrypt", block.Decrypt)
	for i, row := range rows {
		c := tripleDESCipher{tripleSchedule(row.Seeds[0]), tripleSchedule(row.Seeds[1]), tripleSchedule(row.Seeds[2])}
		src := binary.BigEndian.AppendUint64(nil, row.Word)
		var reference [8]byte
		cryptBlock(c.cipher1.subkeys[:], reference[:], src, false)
		cryptBlock(c.cipher2.subkeys[:], reference[:], reference[:], true)
		cryptBlock(c.cipher3.subkeys[:], reference[:], reference[:], false)
		encModel, decModel, ok := strings.Cut(row.Model, "|")
		if !ok {
			t.Fatalf("row %d: expected encryption and decryption results", i)
		}
		before := c
		checkTripleMethod(t, i, "Encrypt", c.Encrypt, src, reference[:], encModel)
		cryptBlock(c.cipher3.subkeys[:], reference[:], src, true)
		cryptBlock(c.cipher2.subkeys[:], reference[:], reference[:], false)
		cryptBlock(c.cipher1.subkeys[:], reference[:], reference[:], true)
		checkTripleMethod(t, i, "Decrypt", c.Decrypt, src, reference[:], decModel)
		if c != before {
			t.Fatalf("row %d: Triple DES receiver was modified", i)
		}
	}
}
