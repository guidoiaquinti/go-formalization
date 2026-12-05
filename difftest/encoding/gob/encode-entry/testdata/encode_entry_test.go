package gob

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"reflect"
	"testing"
)

type entrySigned int64
type entryUnsigned uint64
type entryBool bool

type entrySink struct {
	attempts [][]byte
	accepted bytes.Buffer
	err      error
}

func (s *entrySink) Write(data []byte) (int, error) {
	s.attempts = append(s.attempts, bytes.Clone(data))
	if s.err != nil {
		err := s.err
		s.err = nil
		return 0, err
	}
	return s.accepted.Write(data)
}

func entryUint(v uint64) []byte {
	if v < 128 {
		return []byte{byte(v)}
	}
	var word [8]byte
	binary.BigEndian.PutUint64(word[:], v)
	tail := bytes.TrimLeft(word[:], "\x00")
	return append([]byte{byte(-len(tail))}, tail...)
}
func entryInt(v int64) []byte {
	if v < 0 {
		return entryUint(uint64(-(v+1))*2 + 1)
	}
	return entryUint(uint64(v) * 2)
}
func entryFrame(body []byte) []byte {
	return append(entryUint(uint64(len(body))), body...)
}

func TestGoLeanGobEncodeEntry(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_GOB_ENCODE_ENTRY"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := bufio.NewWriter(f)
	errorsByID := []error{nil, errors.New("prior encoder error"), errors.New("sink refused message")}
	emitDirect := func(data []byte, prior, failure int) {
		t.Helper()
		// String is builtin type 6, followed by the singleton marker and byte length.
		payload := []byte{12, 0}
		payload = append(payload, entryUint(uint64(len(data)))...)
		payload = append(payload, data...)
		sink := &entrySink{err: errorsByID[failure]}
		enc := NewEncoder(sink)
		enc.setError(errorsByID[prior])
		var b encBuffer
		b.Write(make([]byte, 9))
		b.Write(payload)
		enc.writeMessage(sink, &b)
		wantErr := prior
		if prior == 0 {
			wantErr = failure
		}
		want := entryFrame(payload)
		if len(sink.attempts) != 1 || !bytes.Equal(sink.attempts[0], want) || enc.err != errorsByID[wantErr] ||
			!bytes.Equal(b.Bytes(), make([]byte, 9)) || !bytes.Equal(enc.countState.b.Bytes(), entryUint(uint64(len(payload)))) {
			t.Fatalf("writeMessage payload %d prior %d failure %d did not match frame, reserve or error", len(payload), prior, failure)
		}
		fmt.Fprintf(rows, "0 0 0 %d %d", prior, failure)
		for _, v := range payload {
			fmt.Fprintf(rows, " %d", v)
		}
		fmt.Fprintf(rows, "|%x:%d:%d\n", want, b.Len(), wantErr)
	}
	emitPublic := func(op, kind int, n uint64, prior, failure int, named bool) {
		t.Helper()
		var body []byte
		var input any
		switch kind {
		case 0:
			body = append([]byte{4, 0}, entryInt(int64(n))...)
			input = int64(n)
			if named {
				input = entrySigned(n)
			}
		case 1:
			body = append([]byte{6, 0}, entryUint(n)...)
			input = n
			if named {
				input = entryUnsigned(n)
			}
		case 2:
			n %= 2
			body = []byte{2, 0, byte(n)}
			input = n != 0
			if named {
				input = entryBool(n != 0)
			}
		}
		sink := &entrySink{err: errorsByID[failure]}
		enc := NewEncoder(sink)
		nested := new(bytes.Buffer)
		enc.pushWriter(nested)
		enc.setError(errorsByID[prior])
		call := func(input any) error {
			if op == 1 {
				return enc.Encode(input)
			}
			return enc.EncodeValue(reflect.ValueOf(input))
		}
		if err := call(nil); err == nil || err.Error() != "gob: cannot encode nil value" ||
			enc.err != errorsByID[prior] || len(enc.w) != 2 || len(sink.attempts) != 0 {
			t.Fatalf("invalid value changed encoder state: %v", err)
		}
		first := entryFrame(body)
		if err := call(input); err != errorsByID[failure] || enc.err != err ||
			len(sink.attempts) != 1 || !bytes.Equal(sink.attempts[0], first) || enc.writer() != sink ||
			len(enc.w) != 1 || nested.Len() != 0 || !bytes.Equal(enc.byteBuf.Bytes(), make([]byte, 9)) {
			t.Fatalf("entry %d kind %d first call: %v attempts=%x", op, kind, err, sink.attempts)
		}
		next := entryFrame(append([]byte{4, 0}, entryInt(-909)...))
		if err := call(int64(-909)); err != nil || enc.err != nil || len(sink.attempts) != 2 ||
			!bytes.Equal(sink.attempts[1], next) || enc.freeList == nil || !bytes.Equal(enc.byteBuf.Bytes(), make([]byte, 9)) {
			t.Fatalf("entry %d retry: %v attempts=%x", op, err, sink.attempts)
		}
		accepted := next
		if failure == 0 {
			accepted = append(bytes.Clone(first), next...)
		}
		if !bytes.Equal(sink.accepted.Bytes(), accepted) {
			t.Fatal("sink accepted unexpected bytes")
		}
		var got int64
		dec := NewDecoder(bytes.NewReader(next))
		if err := dec.Decode(&got); err != nil || got != -909 {
			t.Fatalf("invalid independent expected frame %d %v", got, err)
		}
		number := fmt.Sprint(n)
		if kind == 0 {
			number = fmt.Sprint(int64(n))
		}
		fmt.Fprintf(rows, "%d %d %s %d %d|%d|%x:%d|%x:0:1\n", op, kind, number, prior, failure, prior, first, failure, next)
	}
	for _, size := range []int{0, 1, 125, 126, 127, 128, 250, 255, 256, 300} {
		for prior := range 2 {
			for _, failure := range []int{0, 2} {
				emitDirect(make([]byte, size), prior, failure)
			}
		}
	}
	for kind := range 3 {
		for _, n := range []uint64{0, 1, 63, 64, 127, 128, math.MaxUint64, 1 << 63} {
			for op := 1; op <= 2; op++ {
				emitPublic(op, kind, n, 1, 2, true)
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for j := range 17000 {
			data := make([]byte, rng.IntN(301))
			for k := range data {
				data[k] = byte(rng.Uint32())
			}
			prior := j % 2
			failure := 2 * ((j / 2) % 2)
			emitDirect(data, prior, failure)
			n := rng.Uint64()
			for op := 1; op <= 2; op++ {
				emitPublic(op, j%3, n, prior, failure, j%5 == 0)
			}
		}
	}
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
