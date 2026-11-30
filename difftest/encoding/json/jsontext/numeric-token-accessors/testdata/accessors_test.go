package jsontext

import (
	"encoding/gob"
	"encoding/json/internal/jsonflags"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"strconv"
	"strings"
	"testing"
)

type numericAccessorFixture struct {
	Kind, Flags int
	Word        uint64
	Raw, Want   string
}

func encodeAccessor[T ~string | ~[]byte](value T) string {
	out := make([]string, 0, len(value))
	for i := range len(value) {
		out = append(out, strconv.Itoa(int(value[i])))
	}
	return strings.Join(out, ",")
}

func tokenAccessorResult(t *testing.T, f func() (string, error), appendCall bool) (out string) {
	t.Helper()
	defer func() {
		if p := recover(); p != nil {
			out = "panic:" + encodeAccessor(fmt.Sprint(p))
		}
	}()
	value, err := f()
	if appendCall {
		if err != nil {
			t.Fatalf("appendNumber returned unexpected error: %v", err)
		}
		return value
	}
	if err == nil {
		return value + ":"
	}
	if !errors.Is(err, strconv.ErrRange) && !errors.Is(err, strconv.ErrSyntax) {
		t.Fatalf("wrong numeric error category: %v", err)
	}
	return value + ":" + encodeAccessor(err.Error())
}

func accessorFixtureToken(c numericAccessorFixture) Token {
	switch c.Kind {
	case 0:
		return Float(math.Float64frombits(c.Word))
	case 1:
		return Float32(math.Float32frombits(uint32(c.Word)))
	case 2:
		return Int(int64(c.Word))
	case 3:
		return Uint(c.Word)
	case 4:
		return rawToken(c.Raw)
	case 5:
		token := rawToken(c.Raw)
		token.raw.baseOffset++
		return token
	case 6:
		return String(c.Raw)
	default:
		return Token{}
	}
}

func checkNumericAccessors(t *testing.T, c numericAccessorFixture) string {
	t.Helper()
	token := accessorFixtureToken(c)
	var flags jsonflags.Flags
	if c.Flags&1 != 0 {
		flags.Set(jsonflags.CanonicalizeRawInts | 1)
	}
	if c.Flags&2 != 0 {
		flags.Set(jsonflags.CanonicalizeRawFloats | 1)
	}
	float64Bits := func(f float64) string {
		return strconv.FormatUint(math.Float64bits(f), 10)
	}
	f64 := tokenAccessorResult(t, func() (string, error) {
		f, err := token.Float()
		return float64Bits(f), err
	}, false)
	f32 := tokenAccessorResult(t, func() (string, error) {
		f, err := token.Float32()
		return strconv.FormatUint(uint64(math.Float32bits(f)), 10), err
	}, false)
	parse := tokenAccessorResult(t, func() (string, error) {
		f, err := token.float(32)
		return float64Bits(f), err
	}, false)
	signed := tokenAccessorResult(t, func() (string, error) {
		i, err := token.Int()
		return strconv.FormatInt(i, 10), err
	}, false)
	unsigned := tokenAccessorResult(t, func() (string, error) {
		u, err := token.Uint()
		return strconv.FormatUint(u, 10), err
	}, false)
	appended := tokenAccessorResult(t, func() (string, error) {
		out, err := token.appendNumber([]byte{112, 0, 255}, &flags)
		return encodeAccessor(out), err
	}, true)
	return strings.Join([]string{f64, f32, parse, signed, unsigned, appended}, "|")
}

func TestGoLeanNumericTokenAccessors(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_NUMERIC_TOKEN_ACCESSORS"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	decoder := gob.NewDecoder(file)
	for i := 0; ; i++ {
		var c numericAccessorFixture
		if err := decoder.Decode(&c); err != nil {
			if err == io.EOF {
				t.Logf("%d numeric token accessor observations per declaration", i)
				return
			}
			t.Fatal(err)
		}
		if got := checkNumericAccessors(t, c); got != c.Want {
			t.Fatalf("case %d %+v: Go got %q, Lean predicted %q", i, c, got, c.Want)
		}
	}
}
