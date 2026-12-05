package main

import (
	"encoding/hex"
	"fmt"
	"log"
	"strings"
)

func encodeShort(dst, src []byte) (panicked bool) {
	defer func() { panicked = recover() != nil }()
	hex.Encode(dst, src)
	return
}

func main() {
	backing := []byte{'.', '.', '.', '!'}
	if !encodeShort(backing[:3], []byte{0xa5, 0xbc}) || string(backing) != "a5b!" {
		log.Fatal("Encode must write the last available high digit and leave the guard intact")
	}
	if skippedHighDigit := "a5.!"; skippedHighDigit == string(backing) {
		log.Fatal("short-destination control did not distinguish a skipped high digit")
	}

	fit := []byte{'x', '?', '?', '?', '?'}
	got := hex.AppendEncode(fit[:1], []byte{0xda, 0xf0})
	if string(got) != "xdaf0" || &got[0] != &fit[0] || cap(got) != cap(fit) {
		log.Fatal("AppendEncode must reuse an exact-fit backing buffer")
	}
	if allocated := append([]byte(nil), got...); &allocated[0] == &fit[0] {
		log.Fatal("exact-fit control did not distinguish forced allocation")
	}
	short := []byte{'x', '!', '!'}
	got = hex.AppendEncode(short[:1], []byte{0xda, 0xf0})
	if string(got) != "xdaf0" || &got[0] == &short[0] || string(short) != "x!!" {
		log.Fatal("AppendEncode growth must preserve original storage")
	}

	const want = "00af10"
	if got := hex.EncodeToString([]byte{0, 0xaf, 0x10}); got != want ||
		strings.ToUpper(got) == want {
		log.Fatalf("EncodeToString case control: got %q", got)
	}

	const prefix = "encoding/hex: invalid byte: "
	for _, f := range []struct {
		byte byte
		want string
	}{
		{0x20, "U+0020 ' '"}, {0x7f, "U+007F"}, {0xa0, "U+00A0"},
		{0xa1, "U+00A1 '¡'"}, {0xad, "U+00AD"}, {0xff, "U+00FF 'ÿ'"},
	} {
		if got := hex.InvalidByteError(f.byte).Error(); got != prefix+f.want {
			log.Fatalf("InvalidByteError(%02x) = %q", f.byte, got)
		}
	}
	if mutant := prefix + "U+00AD '\u00ad'"; mutant == hex.InvalidByteError(0xad).Error() {
		log.Fatal("printability control did not distinguish an included soft hyphen")
	}
	fmt.Println("Hex controls passed for partial writes, exact-fit reuse, growth, lowercase encoding, and error formatting")
}
