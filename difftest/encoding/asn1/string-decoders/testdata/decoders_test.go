package asn1

import (
	"fmt"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"
	"testing"
)

const decodeDigits = "0123456789 "
const decodePrintable = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789 '()+,-./:=?*&"

func validBMPPoint(r rune) bool {
	return r < 0xfffe && (r < 0xd800 || r > 0xdfff) && (r < 0xfdd0 || r > 0xfdef)
}

func exerciseStringDecoder(t *testing.T, rows *strings.Builder, op int, input []byte, want string) {
	t.Helper()
	data := append([]byte(nil), input...)
	var got string
	var err error
	switch op {
	case 0:
		got, err = parseIA5String(data)
	case 1:
		got, err = parseNumericString(data)
	case 2:
		got, err = parsePrintableString(data)
	case 3:
		got, err = parseUTF8String(data)
	case 4:
		got, err = parseT61String(data)
	case 5:
		got, err = parseBMPString(data)
	}
	if err != nil || got != want {
		t.Fatalf("decoder %d(%x) = %x, %v, want %x", op, input, got, err, want)
	}
	if len(data) > 0 {
		data[0] ^= 0xff
		if got != want {
			t.Fatal("returned string changed when modifying the input slice")
		}
	}
	fmt.Fprintf(rows, "%d %d", op, strconv.IntSize/8)
	for _, b := range input {
		fmt.Fprintf(rows, " %d", b)
	}
	fmt.Fprintf(rows, "|%d:%x\n", len(got), got)
}

func exerciseBMP(t *testing.T, rows *strings.Builder, codePoints []rune) {
	t.Helper()
	data := make([]byte, 0, len(codePoints)*2)
	for _, r := range codePoints {
		data = append(data, byte(r>>8), byte(r))
	}
	content := codePoints
	if len(content) > 0 && content[len(content)-1] == 0 {
		content = content[:len(content)-1]
	}
	exerciseStringDecoder(t, rows, 5, data, string(content))
}

func exerciseT61(t *testing.T, rows *strings.Builder, bytes []byte) {
	t.Helper()
	scalars := make([]rune, len(bytes))
	for i, b := range bytes {
		scalars[i] = rune(b)
	}
	exerciseStringDecoder(t, rows, 4, bytes, string(scalars))
}

func TestGoLeanASN1StringDecoders(t *testing.T) {
	var rows strings.Builder
	var boundaries [6]int
	for op := range 4 {
		add := func(s string) { exerciseStringDecoder(t, &rows, op, []byte(s), s); boundaries[op]++ }
		add("")
		switch op {
		case 0, 3:
			for b := range 128 {
				add(string(rune(b)))
			}
			if op == 3 {
				for _, s := range []string{"é", "語", "🙂", "e\u0301", "\ufffd", "\u0080", "\u07ff", "\u0800", "\U00010000", "\U0010ffff", "hello🙂\x00"} {
					add(s)
				}
			}
		case 1:
			for _, r := range decodeDigits {
				add(string(r))
			}
			add("123 456 7890")
		case 2:
			for _, r := range decodePrintable {
				add(string(r))
			}
			add("compatibility *&")
		}
	}
	exerciseT61(t, &rows, nil)
	boundaries[4]++
	for b := range 256 {
		exerciseT61(t, &rows, []byte{byte(b)})
		boundaries[4]++
	}
	exerciseBMP(t, &rows, nil)
	boundaries[5]++
	for _, r := range []rune{0, 1, 0x7f, 0x80, 0x7ff, 0x800, 0xd7ff, 0xe000, 0xfccf, 0xfdcf, 0xfdf0, 0xfffd} {
		for _, points := range [][]rune{{r}, {r, 0}, {0, r, 0, 0}} {
			exerciseBMP(t, &rows, points)
			boundaries[5]++
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for range 17_000 {
			numChars := rng.IntN(13)
			for op := range 4 {
				var content strings.Builder
				for range numChars {
					var r rune
					switch op {
					case 0:
						r = rune(rng.IntN(128))
					case 1:
						r = rune(decodeDigits[rng.IntN(len(decodeDigits))])
					case 2:
						r = rune(decodePrintable[rng.IntN(len(decodePrintable))])
					case 3:
						r = rune(rng.IntN(0x110000))
						if r >= 0xd800 && r <= 0xdfff {
							r = 'é'
						}
					}
					content.WriteRune(r)
				}
				input := content.String()
				exerciseStringDecoder(t, &rows, op, []byte(input), input)
			}
			latin := make([]byte, numChars)
			for i := range latin {
				latin[i] = byte(rng.Uint32())
			}
			exerciseT61(t, &rows, latin)
			bmp := make([]rune, numChars)
			for i := range bmp {
				r := rune(rng.Uint32() & 0xffff)
				if !validBMPPoint(r) {
					r = '語'
				}
				bmp[i] = r
			}
			if rng.IntN(2) == 0 {
				bmp = append(bmp, 0)
			}
			exerciseBMP(t, &rows, bmp)
		}
	}
	t.Logf("boundary profiles in IA5, Numeric, Printable, UTF8, T61, BMP order: %v; plus 51,000 per operation", boundaries)
	if err := os.WriteFile(os.Getenv("GOLEAN_ASN1_STRING_DECODERS"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
