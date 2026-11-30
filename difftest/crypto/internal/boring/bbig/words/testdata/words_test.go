package bbig

import (
	"crypto/internal/boring"
	"encoding/binary"
	"encoding/gob"
	"fmt"
	"io"
	"math/big"
	"os"
	"strconv"
	"strings"
	"testing"
	"unsafe"
)

type bigWordFixture struct {
	Nil, Negative bool
	Words         []uint64
	Want          string
}

func wordView[W ~uint](nilValue bool, words []W, shared bool) string {
	nilBit, sharedBit := 0, 0
	if nilValue {
		nilBit = 1
	}
	if shared {
		sharedBit = 1
	}
	parts := make([]string, 0, len(words))
	for _, word := range words {
		parts = append(parts, strconv.FormatUint(uint64(word), 10))
	}
	return fmt.Sprintf("%d;%d;%d;%s", nilBit, cap(words), sharedBit, strings.Join(parts, ","))
}

func checkBigWords(t *testing.T, c bigWordFixture) string {
	t.Helper()
	var input *big.Int
	var encodedInput boring.BigInt
	var magnitude []byte
	if !c.Nil {
		encodedInput = make(boring.BigInt, len(c.Words))
		magnitude = make([]byte, 8*len(c.Words))
		for i, word := range c.Words {
			encodedInput[i] = uint(word)
			binary.BigEndian.PutUint64(magnitude[8*(len(c.Words)-i-1):], word)
		}
		input = new(big.Int).SetBytes(magnitude)
		if c.Negative {
			input.Neg(input)
		}
	}
	encoded := Enc(input)
	inputShared := input != nil && len(input.Bits()) > 0 && unsafe.SliceData(encoded) == (*uint)(unsafe.SliceData(input.Bits()))
	encView := wordView(encoded == nil, encoded, inputShared)
	decoded := Dec(encodedInput)
	if decoded == nil {
		return encView + "|" + wordView[big.Word](true, nil, false)
	}
	if expect := new(big.Int).SetBytes(magnitude); decoded.Cmp(expect) != 0 {
		t.Fatalf("decoded %s, want unsigned magnitude %s", decoded, expect)
	}
	decodedWords := decoded.Bits()
	outputShared := len(encodedInput) > 0 && unsafe.SliceData(decodedWords) == (*big.Word)(unsafe.SliceData(encodedInput))
	return encView + "|" + wordView(false, decodedWords, outputShared)
}

func TestGoLeanBigWords(t *testing.T) {
	if strconv.IntSize != 64 {
		t.Fatal("word comparison requires a 64-bit Go target")
	}
	file, err := os.Open(os.Getenv("GOLEAN_BORING_BIG_WORDS"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()

	decoder := gob.NewDecoder(file)
	for i := 0; ; i++ {
		var c bigWordFixture
		if err := decoder.Decode(&c); err != nil {
			if err == io.EOF {
				t.Logf("%d conversion observations per declaration", i)
				return
			}
			t.Fatal(err)
		}
		if got := checkBigWords(t, c); got != c.Want {
			t.Fatalf("case %d %+v: Go got %q, Lean predicted %q", i, c, got, c.Want)
		}
	}
}
