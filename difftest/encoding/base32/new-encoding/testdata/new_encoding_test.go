package base32

import (
	"bytes"
	"fmt"
	"math/rand/v2"
	"os"
	"strings"
	"testing"
)

func goLeanConstruct(alphabet []byte) (encoding *Encoding, panicValue any) {
	defer func() { panicValue = recover() }()
	return NewEncoding(string(alphabet)), nil
}

func TestGoLeanBase32NewEncoding(t *testing.T) {
	const standard = "ABCDEFGHIJKLMNOPQRSTUVWXYZ234567"
	var rows strings.Builder
	observe := func(alphabet []byte) {
		code := 0
		var message string
		switch {
		case len(alphabet) != 32:
			code, message = 1, "encoding alphabet is not 32-bytes long"
		default:
			for i, b := range alphabet {
				if b == '\r' || b == '\n' {
					code, message = 2, "encoding alphabet contains newline character"
					break
				}
				if bytes.IndexByte(alphabet[:i], b) >= 0 {
					code, message = 3, "encoding alphabet includes duplicate symbols"
					break
				}
			}
		}
		encoding, panicValue := goLeanConstruct(alphabet)
		if (panicValue != nil) != (code != 0) || (panicValue != nil && panicValue != message) {
			t.Fatalf("alphabet %x: panic=%v want %q", alphabet, panicValue, message)
		}
		rows.WriteByte('0')
		for _, b := range alphabet {
			fmt.Fprintf(&rows, " %d", b)
		}
		fmt.Fprintf(&rows, "|%d", code)
		if code == 0 {
			if !bytes.Equal(encoding.encode[:], alphabet) || encoding.padChar != '=' {
				t.Fatalf("alphabet %x: incorrect encoder fields", alphabet)
			}
			for b, got := range encoding.decodeMap {
				index := bytes.IndexByte(alphabet, byte(b))
				if got != uint8(index) {
					t.Fatalf("alphabet %x: decode[%d]=%d want %d", alphabet, b, got, uint8(index))
				}
			}
			fmt.Fprintf(&rows, " %d", encoding.padChar)
			for _, b := range alphabet {
				fmt.Fprintf(&rows, " %d:%d", b, encoding.decodeMap[b])
			}
		}
		rows.WriteByte('\n')
	}
	for _, alphabet := range []string{"", standard, standard[:31], standard + "\n", standard[:31] + "=",
		"AA" + standard[2:31] + "\r", "\n" + standard[1:31] + "B"} {
		observe([]byte(alphabet))
	}
	var symbols []byte
	for n := range 256 {
		if n != '\n' && n != '\r' {
			symbols = append(symbols, byte(n))
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for j := range 17000 {
			random.Shuffle(len(symbols), func(a, b int) { symbols[a], symbols[b] = symbols[b], symbols[a] })
			alphabet := bytes.Clone(symbols[:32])
			position := 1 + random.IntN(31)
			switch j % 4 {
			case 1:
				alphabet[position] = '\r'
			case 2:
				alphabet[position] = alphabet[random.IntN(position)]
			case 3:
				alphabet = alphabet[:random.IntN(32)]
			}
			observe(alphabet)
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_BASE32_NEW_ENCODING_ROWS"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
