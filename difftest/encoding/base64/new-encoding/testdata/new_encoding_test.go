package base64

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

func TestGoLeanBase64NewEncoding(t *testing.T) {
	const standard = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/"
	var rows strings.Builder
	observe := func(alphabet []byte) {
		code := 0
		var message string
		switch {
		case len(alphabet) != 64:
			code, message = 1, "encoding alphabet is not 64-bytes long"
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
			if !bytes.Equal(encoding.encode[:], alphabet) || encoding.padChar != '=' || encoding.strict {
				t.Fatalf("alphabet %x: incorrect encoder fields", alphabet)
			}
			for b, got := range encoding.decodeMap {
				index := bytes.IndexByte(alphabet, byte(b))
				if got != uint8(index) {
					t.Fatalf("alphabet %x: decode[%d]=%d want %d", alphabet, b, got, uint8(index))
				}
			}
			fmt.Fprintf(&rows, " %d %t", encoding.padChar, encoding.strict)
			for _, b := range alphabet {
				fmt.Fprintf(&rows, " %d:%d", b, encoding.decodeMap[b])
			}
		}
		rows.WriteByte('\n')
	}
	for _, alphabet := range []string{"", standard, standard[:63], standard + "\n", standard[:63] + "=",
		"AA" + standard[2:63] + "\r", "\n" + standard[1:63] + "B"} {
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
			alphabet := bytes.Clone(symbols[:64])
			position := 1 + random.IntN(63)
			switch j % 4 {
			case 1:
				alphabet[position] = '\r'
			case 2:
				alphabet[position] = alphabet[random.IntN(position)]
			case 3:
				alphabet = alphabet[:random.IntN(64)]
			}
			observe(alphabet)
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_BASE64_NEW_ENCODING_ROWS"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
