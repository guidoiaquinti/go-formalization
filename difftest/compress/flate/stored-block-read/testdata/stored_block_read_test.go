package flate

import (
	"bytes"
	"encoding/gob"
	"errors"
	"fmt"
	"io"
	"os"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

type storedCallback struct{ Code, Value int }
type storedBlockFixture struct {
	Window, Output, Input                                                    []byte
	Actions                                                                  []storedCallback
	Read, Written, Full, Final, Error, Copy, Chunk, Terminal, Last, Capacity int
	Want                                                                     string
}

var storedCustom = errors.New("test reader error")
var storedErrors = []error{nil, io.EOF, io.ErrUnexpectedEOF, storedCustom}
var storedPanic = new(int)

type storedInput struct {
	left     []byte
	chunk    int
	failure  error
	withLast bool
	calls    int
}

func (r *storedInput) Read(out []byte) (int, error) {
	r.calls++
	if len(r.left) == 0 {
		return 0, r.failure
	}
	n := copy(out, r.left[:min(len(r.left), r.chunk)])
	r.left = r.left[n:]
	if r.withLast && len(r.left) == 0 {
		return n, r.failure
	}
	return n, nil
}

func (r *storedInput) ReadByte() (byte, error) {
	var one [1]byte
	n, err := r.Read(one[:])
	if n == 1 {
		return one[0], nil
	}
	return 0, err
}

func storedReader(c storedBlockFixture) (*decompressor, *storedInput) {
	reader := &storedInput{left: c.Input, chunk: c.Chunk, failure: storedErrors[c.Terminal], withLast: c.Last != 0}
	f := &decompressor{r: reader, roffset: 17, b: 12345, nb: 11, buf: [4]byte{7, 8, 9, 10}, final: c.Final != 0,
		err: storedErrors[c.Error], toRead: bytes.Clone(c.Output), step: (*decompressor).huffmanBlock, copyLen: c.Copy}
	f.dict = dictDecoder{hist: bytes.Clone(c.Window), rdPos: c.Read, wrPos: c.Written, full: c.Full != 0}
	return f, reader
}

func storedError(t *testing.T, err error, offset int64) int {
	t.Helper()
	for i, choice := range storedErrors {
		if choice == err {
			return i
		}
	}
	if corrupt, ok := err.(CorruptInputError); ok && int64(corrupt) == offset {
		return 4
	}
	t.Fatalf("unexpected stored-block error %v at offset %d", err, offset)
	return 0
}

func storedNumbers[T ~int | ~byte](values ...T) string {
	out := make([]string, 0, len(values))
	for _, v := range values {
		out = append(out, strconv.Itoa(int(v)))
	}
	return strings.Join(out, ",")
}
func storedBit(b bool) int {
	if b {
		return 1
	}
	return 0
}

func storedState(t *testing.T, f *decompressor, r *storedInput, callbacks int) string {
	t.Helper()
	step := 3
	switch reflect.ValueOf(f.step).Pointer() {
	case reflect.ValueOf((*decompressor).nextBlock).Pointer():
		step = 1
	case reflect.ValueOf((*decompressor).copyData).Pointer():
		step = 2
	case reflect.ValueOf((*decompressor).huffmanBlock).Pointer():
		step = 4
	}
	return strings.Join([]string{
		storedNumbers(int(f.roffset), int(f.b), int(f.nb), storedBit(f.final), storedError(t, f.err, f.roffset),
			step, f.copyLen, callbacks, r.calls), storedNumbers(f.dict.rdPos, f.dict.wrPos, storedBit(f.dict.full)),
		storedNumbers(f.buf[:]...), storedNumbers(f.dict.hist...), storedNumbers(f.toRead...), storedNumbers(r.left...),
	}, ";")
}

func storedOutput(value int) []byte {
	var data []byte
	for i := range value % 5 {
		data = append(data, byte(i+value))
	}
	return data
}

func storedRead(t *testing.T, c storedBlockFixture) (result string) {
	t.Helper()
	f, r := storedReader(c)
	called, n, status := 0, 0, 0
	f.step = func(f *decompressor) {
		if called >= len(c.Actions) {
			panic("nonterminating callback schedule")
		}
		a := c.Actions[called]
		called++
		switch a.Code {
		case 0:
			if f.dict.availWrite() > 0 {
				f.dict.writeByte(byte(a.Value))
			}
			f.roffset++
		case 1:
			f.toRead = storedOutput(a.Value)
		case 2:
			f.err = storedErrors[1+a.Value%3]
			if a.Value%2 == 1 {
				f.toRead = storedOutput(a.Value)
			}
		default:
			panic(storedPanic)
		}
	}
	dst := bytes.Repeat([]byte{165}, c.Capacity)
	defer func() {
		if problem := recover(); problem != nil {
			if problem != storedPanic {
				panic(problem)
			}
			status = 5
		}
		result = fmt.Sprintf("%d,%d;%s;%s", n, status, storedNumbers(dst...), storedState(t, f, r, called))
	}()
	var err error
	n, err = f.Read(dst)
	status = storedError(t, err, f.roffset)
	return ""
}

func storedTrace(t *testing.T, c storedBlockFixture) []string {
	t.Helper()
	f, r := storedReader(c)
	f.dataBlock()
	data := storedState(t, f, r, 0)
	f, r = storedReader(c)
	f.copyData()
	copy := storedState(t, f, r, 0)
	f, r = storedReader(c)
	f.finishBlock()
	finished := storedState(t, f, r, 0)
	return []string{data, copy, finished, storedRead(t, c)}
}

func TestGoLeanStoredBlockRead(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_FLATE_STORED_BLOCK_READ"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	decoder := gob.NewDecoder(file)
	for i := 0; ; i++ {
		var c storedBlockFixture
		if err := decoder.Decode(&c); err != nil {
			if err == io.EOF {
				t.Logf("%d stored-block and callback read observations", i)
				return
			}
			t.Fatal(err)
		}
		got, want := storedTrace(t, c), strings.Split(c.Want, "|")
		c.Want = ""
		for part, value := range got {
			if value != want[part] {
				t.Fatalf("case %d operation %d %+v: Go got %q, Lean predicted %q", i, part, c, value, want[part])
			}
		}
	}
}
