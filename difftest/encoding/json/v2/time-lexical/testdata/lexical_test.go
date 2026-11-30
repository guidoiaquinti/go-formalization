package json

import (
	"bufio"
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestGoLeanTimeLexical(t *testing.T) {
	testGoLeanTimeLexical(t, 62200)
}

func testGoLeanTimeLexical(t *testing.T, expectedRows int) {
	t.Helper()
	f, err := os.Open(os.Getenv("GOLEAN_JSONV2_TIME_LEXICAL"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(bufio.NewReader(f))
	octets := func(b []byte) string {
		fields := make([]string, len(b))
		for i, v := range b {
			fields[i] = strconv.Itoa(int(v))
		}
		return strings.Join(fields, ",")
	}
	for i := 0; ; i++ {
		var r struct {
			Sec, Nsec           int64
			Magnitude, N        uint64
			Width, Flags        int
			Target              byte
			Input, Prefix, Want string
		}
		if err := dec.Decode(&r); err == io.EOF && i == expectedRows {
			return
		} else if err != nil {
			t.Fatalf("row %d: %v", i, err)
		}
		power := uint64(1)
		for range r.Width {
			power *= 10
		}
		input := []byte(r.Input)
		sign, mag := mayAppendDurationSign([]byte(r.Prefix), time.Duration(r.Sec))
		applied := mayApplyDurationSign(r.Magnitude, r.Flags&1 != 0)
		sec, nsec := negateSecNano(r.Sec, r.Nsec)
		parsed, pok := parsePaddedBase10(input, power)
		fraction, fok := parseFracBase10(input, power)
		body, neg := consumeSign(input, r.Flags&2 != 0)
		before, after := bytesCutByte(input, r.Target, r.Flags&4 != 0)
		suffix := "-"
		if after != nil {
			suffix = octets(after)
		}
		got := fmt.Sprintf("%s|%d|%d|%d|%d|%s|%s|%d:%t|%d:%t|%s:%t|%s|%s|%d", octets(sign), mag, applied, sec, nsec,
			octets(appendPaddedBase10([]byte(r.Prefix), r.N, power)), octets(appendFracBase10([]byte(r.Prefix), r.N, power)),
			parsed, pok, fraction, fok, octets(body), neg, octets(before), suffix, parseDec2(input))
		if got != r.Want {
			t.Fatalf("row %d input %q: Go %q, Lean %q", i, r.Input, got, r.Want)
		}
	}
}
