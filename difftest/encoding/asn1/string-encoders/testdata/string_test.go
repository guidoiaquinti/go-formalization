package asn1

import (
	"bytes"
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
	"strings"
	"testing"
)

const ordinaryPrintable = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789 '()+,-./:=?"
const numericAlphabet = "0123456789 "

func validForAlphabet(s, alphabet string) bool {
	for _, r := range s {
		if !strings.ContainsRune(alphabet, r) {
			return false
		}
	}
	return true
}

func encoderObservation(t *testing.T, e encoder, err error, input string, accepted bool, errorMsg string) string {
	t.Helper()
	if !accepted {
		var structural StructuralError
		if e != nil || !errors.As(err, &structural) || structural.Msg != errorMsg {
			t.Fatalf("encoding %q: encoder=%v error=%v, want StructuralError{%q}", input, e, err, errorMsg)
		}
		return structural.Msg
	}
	if err != nil || e == nil || e.Len() != len(input) {
		t.Fatalf("encoding %q: encoder=%v error=%v, want length %d", input, e, err, len(input))
	}
	backing := bytes.Repeat([]byte{0xfa}, len(input)+3)
	e.Encode(backing[1:])
	encoded := backing[1 : 1+len(input)]
	if string(encoded) != input || backing[0] != 0xfa || backing[len(backing)-2] != 0xfa || backing[len(backing)-1] != 0xfa {
		t.Fatalf("encoding %q: guarded bytes=%x", input, backing)
	}
	return fmt.Sprintf("%d:%x", e.Len(), encoded)
}

func exerciseStringEncoders(t *testing.T, rows *strings.Builder, input string) {
	t.Helper()
	fmt.Fprint(rows, 1)
	for i := range len(input) {
		fmt.Fprintf(rows, " %d", input[i])
	}
	ia5, e1 := makeIA5String(input)
	ascii := !strings.ContainsFunc(input, func(r rune) bool { return r > 127 })
	numeric, e2 := makeNumericString(input)
	printable, e3 := makePrintableString(input)
	utf8 := makeUTF8String(input)
	fmt.Fprintf(rows, "|%s|%s|%s|%s\n",
		encoderObservation(t, ia5, e1, input, ascii, "IA5String contains invalid character"),
		encoderObservation(t, numeric, e2, input, validForAlphabet(input, numericAlphabet), "NumericString contains invalid character"),
		encoderObservation(t, printable, e3, input, validForAlphabet(input, ordinaryPrintable+"*"), "PrintableString contains invalid character"),
		encoderObservation(t, utf8, nil, input, true, ""))
}

func TestGoLeanASN1StringEncoders(t *testing.T) {
	var rows strings.Builder
	for i := range 256 {
		for star := range 2 {
			for amp := range 2 {
				want := strings.ContainsRune(ordinaryPrintable, rune(i)) || star == 1 && i == '*' || amp == 1 && i == '&'
				got := isPrintable(byte(i), asteriskFlag(star == 1), ampersandFlag(amp == 1))
				if got != want {
					t.Fatalf("isPrintable(%d, %d, %d)=%t, want %t", i, star, amp, got, want)
				}
				fmt.Fprintf(&rows, "0 %d %d %d|%t\n", i, star, amp, got)
			}
		}
	}
	boundaries := []string{"", "é", "語", "🙂", "e\u0301", "123 456", "A*B", "A&B", "123\t4", "A\x00B", "A\x7fB", "+ -: = ?"}
	for i := range 128 {
		boundaries = append(boundaries, string(rune(i)))
	}
	for _, input := range boundaries {
		exerciseStringEncoders(t, &rows, input)
	}
	alphabets := [][]rune{[]rune(numericAlphabet), []rune(ordinaryPrintable + "*"), []rune("0123* &é語🙂\x00\t\n\x7f")}
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for range 17_000 {
			alphabet := alphabets[rng.IntN(len(alphabets))]
			var input strings.Builder
			for range rng.IntN(25) {
				input.WriteRune(alphabet[rng.IntN(len(alphabet))])
			}
			exerciseStringEncoders(t, &rows, input.String())
		}
	}
	t.Logf("1,024 exhaustive classification profiles, %d encoder boundaries, 51,000 seeded strings", len(boundaries))
	if err := os.WriteFile(os.Getenv("GOLEAN_ASN1_STRING_ENCODERS"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
