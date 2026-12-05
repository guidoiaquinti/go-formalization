package gob

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"testing"
)

func TestGoLeanGobDecBuffer(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_GOB_DEC_BUFFER"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := bufio.NewWriter(f)
	emit := func(raw []byte, readLen, dropLen, spare int) {
		t.Helper()
		source := make([]byte, len(raw), len(raw)+spare)
		copy(source, raw)
		var d decBuffer
		d.SetBytes(source)
		alias := func(got []byte, offset int) {
			t.Helper()
			if len(got) != len(source)-offset || cap(got) != cap(source)-offset {
				t.Fatal("buffer view length/capacity mismatch")
			}
			if cap(got) > 0 && &got[:cap(got)][0] != &source[:cap(source)][offset] {
				t.Fatal("buffer view lost backing storage")
			}
		}
		alias(d.Bytes(), 0)
		dest := bytes.Repeat([]byte{0xA7}, readLen+2)
		n, readErr := d.Read(dest[1 : readLen+1])
		wantRead := min(len(raw), readLen)
		readEOF := readLen > 0 && len(raw) == 0
		if n != wantRead || (readErr == io.EOF) != readEOF || readErr != nil && readErr != io.EOF ||
			!bytes.Equal(dest[1:n+1], raw[:wantRead]) || !bytes.Equal(dest[n+1:], bytes.Repeat([]byte{0xA7}, readLen+1-n)) || dest[0] != 0xA7 {
			t.Fatalf("read len %d into cap %d: unexpected %d %v", len(raw), readLen, n, readErr)
		}
		b, byteErr := d.ReadByte()
		byteEOF := wantRead == len(raw)
		wantByte := byte(0)
		offset := wantRead
		if !byteEOF {
			wantByte = raw[wantRead]
			offset++
		}
		if b != wantByte || (byteErr == io.EOF) != byteEOF || byteErr != nil && byteErr != io.EOF {
			t.Fatalf("ReadByte got %d %v", b, byteErr)
		}
		dropStatus := "ok"
		func() {
			defer func() {
				if failure := recover(); failure != nil {
					if failure != "drop" {
						panic(failure)
					}
					dropStatus = "drop"
				}
			}()
			d.Drop(dropLen)
		}()
		if dropLen > len(raw)-offset {
			if dropStatus != "drop" {
				t.Fatal("oversized drop did not panic")
			}
		} else {
			if dropStatus != "ok" {
				t.Fatal("valid drop panicked")
			}
			offset += dropLen
		}
		view := d.Bytes()
		alias(view, offset)
		if d.Len() != len(raw)-offset || !bytes.Equal(view, raw[offset:]) {
			t.Fatal("unread suffix differs")
		}
		if len(view) > 0 {
			source[offset] ^= 255
			if view[0] != source[offset] {
				t.Fatal("view didn't observe backing mutation")
			}
			source[offset] ^= 255
		}
		previousView := bytes.Clone(view)
		d.Reset()
		if d.Len() != 0 || len(d.Bytes()) != 0 || cap(d.Bytes()) != cap(source) ||
			cap(source) > 0 && &d.Bytes()[:cap(source)][0] != &source[:cap(source)][0] {
			t.Fatal("Reset did not preserve the original backing allocation")
		}
		replacement := []byte{255, 0}
		d.SetBytes(replacement)
		if d.Len() != 2 || !bytes.Equal(d.Bytes(), replacement) || &d.Bytes()[0] != &replacement[0] {
			t.Fatal("SetBytes did not install replacement")
		}
		fmt.Fprintf(rows, "%d %d %d", readLen, dropLen, spare)
		for _, v := range raw {
			fmt.Fprintf(rows, " %d", v)
		}
		fmt.Fprintf(rows, "|%x:%t|%d:%t|%s:%d:%x|0:%d|%x\n", dest[1:n+1], readEOF, b, byteEOF, dropStatus, len(previousView), previousView, cap(source), d.Bytes())
	}
	for _, raw := range [][]byte{nil, {0}, {0, 127, 128, 255}} {
		for _, readLen := range []int{0, 1, len(raw), len(raw) + 1} {
			for _, dropLen := range []int{0, 1, len(raw), len(raw) + 1} {
				for spare := range 2 {
					emit(raw, readLen, dropLen, spare)
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for range 17000 {
			data := make([]byte, rng.IntN(33))
			for i := range data {
				data[i] = byte(rng.Uint32())
			}
			emit(data, rng.IntN(36), rng.IntN(36), rng.IntN(9))
		}
	}
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
