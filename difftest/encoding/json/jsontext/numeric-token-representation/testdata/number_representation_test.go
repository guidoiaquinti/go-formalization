package jsontext

import (
	"encoding/gob"
	"fmt"
	"io"
	"math"
	"math/big"
	"os"
	"strconv"
	"strings"
	"testing"
)

type numericRepresentationFixture struct {
	Wide   uint64
	Narrow uint32
	Raw    []byte
	Want   string
}

func encodeNumericRepresentation[T ~[]byte | ~string](bytes T) string {
	values := make([]string, 0, len(bytes))
	for i := range len(bytes) {
		values = append(values, strconv.Itoa(int(bytes[i])))
	}
	return strings.Join(values, ",")
}

func showNumericRepresentation(t *testing.T, token Token) string {
	t.Helper()
	if token.raw == nil {
		return fmt.Sprintf("typed:%s:%d", encodeNumericRepresentation(token.str), token.num)
	}
	tag := 0
	if token.raw == zeroNumber.raw {
		tag = 9
	}
	if token.raw.prevStart != 0 || token.raw.previousOffsetStart() != 0 || token.num != 0 || token.str != "" {
		t.Fatal("raw token offset or typed payload is nonzero")
	}
	return fmt.Sprintf("raw:%d:%s:%d", tag, encodeNumericRepresentation(token.raw.buf), token.raw.prevEnd)
}

func numericRepresentation(t *testing.T, c numericRepresentationFixture) string {
	t.Helper()
	token := rawToken(string(c.Raw))
	if token.raw == rawToken(string(c.Raw)).raw {
		t.Fatal("raw token reused its decode buffer")
	}

	float := math.Float64frombits(c.Wide)
	i, u := f64toi64(float), f64tou64(float)
	var wantI int64
	var wantU uint64
	if !math.IsNaN(float) {
		exact := new(big.Float).SetFloat64(float)
		wantI, _ = exact.Int64()
		wantU, _ = exact.Uint64()
	}
	if i != wantI || u != wantU {
		t.Fatalf("integer conversion of 0x%x got %d,%d, want %d,%d", c.Wide, i, u, wantI, wantU)
	}
	narrow := math.Float32frombits(c.Narrow)
	return fmt.Sprintf("%s|%s|%s|%d|%d", showNumericRepresentation(t, token),
		showNumericRepresentation(t, Float(float)), showNumericRepresentation(t, Float32(narrow)), i, u)
}

func TestGoLeanNumericTokenRepresentation(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_JSONTEXT_NUMERIC_TOKEN_REPRESENTATION"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	decoder := gob.NewDecoder(file)
	for i := 0; ; i++ {
		var c numericRepresentationFixture
		if err := decoder.Decode(&c); err != nil {
			if err == io.EOF {
				t.Logf("%d numeric token representation observations per declaration", i)
				return
			}
			t.Fatal(err)
		}
		if got := numericRepresentation(t, c); got != c.Want {
			t.Fatalf("case %d %+v: Go got %q, Lean predicted %q", i, c, got, c.Want)
		}
	}
}
