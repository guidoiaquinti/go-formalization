package gob

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"testing"
)

func TestGoLeanGobEncoderState(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_GOB_ENCODER_STATE"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := bufio.NewWriter(f)
	errorsByID := []error{nil, errors.New("encoder sentinel one"), errors.New("encoder sentinel two")}
	writeDelta := func(dest *bytes.Buffer, delta int) {
		if delta < 128 {
			dest.WriteByte(byte(delta))
			return
		}
		var data [8]byte
		binary.BigEndian.PutUint64(data[:], uint64(delta))
		trimmed := bytes.TrimLeft(data[:], "\x00")
		dest.WriteByte(byte(-len(trimmed)))
		dest.Write(trimmed)
	}
	emit := func(root, left, right, firstErr, secondErr, order, start, field, delta int) {
		t.Helper()
		writers := []io.Writer{nil, new(bytes.Buffer), new(bytes.Buffer), new(bytes.Buffer)}
		enc := NewEncoder(writers[root])
		current := func(id, depth int) {
			t.Helper()
			if enc.writer() != writers[id] || len(enc.w) != depth {
				t.Fatalf("writer %d depth %d", id, depth)
			}
		}
		current(root, 1)
		if enc.sent == nil || len(enc.sent) != 0 || enc.err != nil || enc.freeList != nil ||
			enc.countState == nil || enc.countState.enc != enc || enc.countState.b == nil ||
			enc.countState.fieldnum != 0 || enc.countState.sendZero || enc.countState.b.Len() != 0 {
			t.Fatal("uninitialized encoder")
		}
		enc.pushWriter(writers[left])
		current(left, 2)
		enc.pushWriter(writers[right])
		current(right, 3)
		enc.popWriter()
		current(left, 2)
		enc.popWriter()
		current(root, 1)
		enc.setError(errorsByID[firstErr])
		if enc.err != errorsByID[firstErr] {
			t.Fatal("first error lost")
		}
		enc.setError(nil)
		if enc.err != errorsByID[firstErr] {
			t.Fatal("nil error reset a prior error")
		}
		enc.setError(errorsByID[secondErr])
		retained := firstErr
		if retained == 0 {
			retained = secondErr
		}
		if enc.err != errorsByID[retained] {
			t.Fatal("did not preserve first nonnil error")
		}
		firstBuffer := &encBuffer{data: []byte{9}}
		secondBuffer := new(encBuffer)
		a, b := enc.newEncoderState(firstBuffer), enc.newEncoderState(secondBuffer)
		if a == b || a == enc.countState || b == enc.countState || a.enc != enc || b.enc != enc ||
			a.b != firstBuffer || b.b != secondBuffer || !bytes.Equal(firstBuffer.Bytes(), []byte{9}) ||
			cap(secondBuffer.data) != len(secondBuffer.scratch) || &secondBuffer.data[:1][0] != &secondBuffer.scratch[0] {
			t.Fatal("new encoder state owner, buffer or identity differed")
		}
		a.sendZero, b.sendZero = true, true
		a.fieldnum, b.fieldnum = 99, 103
		release1, release2 := a, b
		want1, want2 := 1, 0
		if order == 1 {
			release1, release2 = b, a
			want1, want2 = 0, 1
		}
		enc.freeEncoderState(release1)
		if enc.freeList != release1 {
			t.Fatal("first release did not become head")
		}
		enc.freeEncoderState(release2)
		if enc.freeList != release2 || release2.next != release1 {
			t.Fatal("release order differed")
		}
		used, other := enc.newEncoderState(firstBuffer), enc.newEncoderState(secondBuffer)
		if used != release2 || other != release1 || used.enc != enc || other.enc != enc ||
			used.b != firstBuffer || other.b != secondBuffer || enc.freeList != nil ||
			used.sendZero || other.sendZero || used.fieldnum != 0 || other.fieldnum != 0 {
			t.Fatal("reused encoder state was not initialized to the new borrow")
		}
		used.fieldnum = start
		used.update(nil)
		if used.fieldnum != start || !bytes.Equal(firstBuffer.Bytes(), []byte{9}) {
			t.Fatal("nil instruction changed state")
		}
		var want bytes.Buffer
		want.WriteByte(9)
		used.update(&encInstr{field: field})
		writeDelta(&want, field-start)
		if used.fieldnum != field || !bytes.Equal(firstBuffer.Bytes(), want.Bytes()) {
			t.Fatal("first field delta differed")
		}
		used.update(&encInstr{field: field + delta})
		writeDelta(&want, delta)
		if used.fieldnum != field+delta || !bytes.Equal(firstBuffer.Bytes(), want.Bytes()) {
			t.Fatal("second field delta differed")
		}
		fmt.Fprintf(rows, "%d %d %d %d %d %d %d %d %d|%d,%d,%d,%d,%d|%d|%d,%d|%d:%x\n",
			root, left, right, firstErr, secondErr, order, start, field, delta, root, left, right, left, root, retained, want1, want2, used.fieldnum, want.Bytes())
	}
	for root := range 4 {
		for first := range 3 {
			for second := range 3 {
				for order := range 2 {
					emit(root, 1, 2, first, second, order, -1, 0, 127)
					emit(root, 3, 0, first, second, order, 0, 0, 128)
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for range 17000 {
			start := rng.IntN(10) - 1
			emit(rng.IntN(4), rng.IntN(4), rng.IntN(4), rng.IntN(3), rng.IntN(3), rng.IntN(2), start, start+rng.IntN(2048), rng.IntN(1<<20))
		}
	}
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
