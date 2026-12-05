package quotedprintable

import (
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanQuotedPrintableHelpers(t *testing.T) {
	var rows strings.Builder
	render := func(value byte, err error, input []byte) string {
		if err == nil {
			return fmt.Sprintf("ok:%d", value)
		}
		if err == io.ErrUnexpectedEOF && len(input) < 2 {
			return "err:256"
		}
		for _, b := range input {
			if _, parseErr := strconv.ParseUint(string([]byte{b}), 16, 4); parseErr != nil {
				if want := fmt.Sprintf("quotedprintable: invalid hex byte 0x%02x", b); err.Error() != want || value != 0 {
					t.Fatalf("input %x: value=%d error=%v want %q", input, value, err, want)
				}
				return fmt.Sprintf("err:%d", b)
			}
		}
		t.Fatalf("unexpected error %v for input %x", err, input)
		return ""
	}
	observe := func(r rune, b byte, input []byte) {
		one, oneErr := fromHex(b)
		want, wantErr := strconv.ParseUint(string([]byte{b}), 16, 4)
		if (oneErr != nil) != (wantErr != nil) || uint64(one) != want {
			t.Fatalf("fromHex(%d)=(%d,%v), want (%d,%v)", b, one, oneErr, want, wantErr)
		}
		two, twoErr := readHexByte(input)
		if len(input) >= 2 {
			want, wantErr = strconv.ParseUint(string(input[:2]), 16, 8)
			if twoErr == nil && (wantErr != nil || uint64(two) != want) {
				t.Fatalf("readHexByte(%x)=(%d,%v), want (%d,%v)", input, two, twoErr, want, wantErr)
			}
		}
		fmt.Fprintf(&rows, "%d %d", r, b)
		for _, value := range input {
			fmt.Fprintf(&rows, " %d", value)
		}
		if oneErr != nil && oneErr.Error() != fmt.Sprintf("quotedprintable: invalid hex byte 0x%02x", b) {
			t.Fatalf("fromHex(%d): unexpected error %v", b, oneErr)
		}
		oneResult := fmt.Sprintf("ok:%d", one)
		if oneErr != nil {
			oneResult = fmt.Sprintf("err:%d", b)
		}
		fmt.Fprintf(&rows, "|%t %t %s %s\n", isQPDiscardWhitespace(r), isWhitespace(b), oneResult, render(two, twoErr, input))
	}
	observe(-1, 0, nil)
	for b := range 256 {
		observe(rune(b), byte(b), []byte{byte(b)})
	}
	for i, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for pair := i; pair < 65536; pair += 3 {
			b := byte(pair >> 8)
			observe(rune(random.Uint32()), b, []byte{b, byte(pair)})
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_QUOTEDPRINTABLE_HELPERS_ROWS"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
