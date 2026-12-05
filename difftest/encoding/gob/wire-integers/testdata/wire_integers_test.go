package gob

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"math"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"
	"testing"
)

type wireNamedUint uint64
type wireNamedInt int64

func referenceWireUint(payload []byte) (value uint64, offset int, status string) {
	if len(payload) == 0 {
		return 0, 0, "eof"
	}
	if payload[0] < 128 {
		return uint64(payload[0]), 1, "ok"
	}
	width := 256 - int(payload[0])
	if width > 8 {
		return 0, 1, "width"
	}
	if len(payload)-1 < width {
		return 0, 1, "short"
	}
	var octets [8]byte
	copy(octets[8-width:], payload[1:width+1])
	return binary.BigEndian.Uint64(octets[:]), 1 + width, "ok"
}

func TestGoLeanGobWireIntegers(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_GOB_WIRE_INTEGERS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := bufio.NewWriter(f)
	payloadFor := func(source any) []byte {
		t.Helper()
		var wire bytes.Buffer
		if err := NewEncoder(&wire).Encode(source); err != nil {
			t.Fatal(err)
		}
		dec := NewDecoder(&wire)
		if dec.decodeTypeSequence(false); dec.err != nil {
			t.Fatal(dec.err)
		}
		state := dec.newDecoderState(&dec.buf)
		defer dec.freeDecoderState(state)
		if delta := state.decodeUint(); delta != 0 {
			t.Fatal("missing singleton marker")
		}
		return bytes.Clone(state.b.Bytes())
	}
	text := func(status, value string, left int) string { return fmt.Sprintf("%s:%s:%d", status, value, left) }
	emit := func(payload []byte) {
		t.Helper()
		u, offset, status := referenceWireUint(payload)
		var want []string
		if status != "ok" {
			for range 5 {
				want = append(want, text(status, "", len(payload)-offset))
			}
		} else {
			s := int64(u / 2)
			if u%2 == 1 {
				s = -s - 1
			}
			length, valid := uint64(0), u <= uint64(len(payload)-offset)
			if valid {
				length = u
			}
			_, second, secondStatus := referenceWireUint(payload[offset:])
			left := len(payload) - offset
			want = []string{text("ok", strconv.FormatUint(u, 10), left), text("ok", strconv.FormatInt(s, 10), left),
				text("ok", fmt.Sprintf("%d,%t", length, valid), left), text("ok", "", left), text(secondStatus, "", left-second)}
		}
		var got []string
		for i := range 5 {
			dec := new(Decoder)
			dec.buf.SetBytes(payload)
			state := dec.newDecoderState(&dec.buf)
			value, result := "", "ok"
			var panicErr error
			func() {
				defer catchError(&panicErr)
				switch i {
				case 0:
					value = strconv.FormatUint(state.decodeUint(), 10)
				case 1:
					value = strconv.FormatInt(state.decodeInt(), 10)
				case 2:
					n, ok := state.getLength()
					value = fmt.Sprintf("%d,%t", n, ok)
				case 3:
					ignoreUint(nil, state, noValue)
				case 4:
					ignoreTwoUints(nil, state, noValue)
				}
			}()
			switch {
			case panicErr == nil:
			case panicErr == io.EOF:
				result = "eof"
			case panicErr == errBadUint:
				result = "width"
			case strings.Contains(panicErr.Error(), "invalid uint data length"):
				result = "short"
			default:
				t.Fatalf("unexpected error %v", panicErr)
			}
			got = append(got, text(result, value, dec.buf.Len()))
			dec.freeDecoderState(state)
		}
		if a, b := strings.Join(got, "|"), strings.Join(want, "|"); a != b {
			t.Fatalf("payload %x: got %q want %q", payload, a, b)
		}
		fmt.Fprint(rows, strconv.IntSize)
		for _, v := range payload {
			fmt.Fprintf(rows, " %d", v)
		}
		fmt.Fprintf(rows, "|%s\n", strings.Join(want, "|"))
	}
	emit(nil)
	for _, n := range []uint64{0, 1, 127, 128, 255, 256, 1 << 32, math.MaxUint64} {
		first := payloadFor(wireNamedUint(n))
		second := payloadFor(wireNamedInt(int64(n)))
		emit(first)
		emit(first[:len(first)-1])
		emit(append(bytes.Clone(first), second...))
		emit(append(bytes.Clone(first), second[:len(second)-1]...))
	}
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for i := range 17000 {
			var first, second []byte
			switch i % 5 {
			case 0, 1:
				first = payloadFor(wireNamedUint(rng.Uint64()))
				second = payloadFor(wireNamedInt(int64(rng.Uint64())))
				if i%5 == 1 {
					second = second[:len(second)-1]
				}
			case 2:
				first = payloadFor(wireNamedUint(rng.Uint64()))
				first = first[:len(first)-1]
			default:
				first = payloadFor(wireNamedUint(rng.Uint64() % 12))
				second = make([]byte, rng.IntN(13))
				// Use individual canonical one-byte integers as the trailing payload.
				for j := range second {
					second[j] = byte(rng.Uint32() % 128)
				}
			}
			emit(append(first, second...))
		}
	}
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
