package flate

import (
	"bufio"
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

type readerLifecycleFixture struct {
	Old, Current, Length1, Salt1, Length2, Salt2, Status int
	Want                                                 string
}

type lifecycleByteReader struct {
	*bytes.Reader
	closed bool
}

func (r *lifecycleByteReader) Close() error { r.closed = true; return nil }

type lifecycleReadOnly struct {
	io.Reader
	closed bool
}

func (r *lifecycleReadOnly) Close() error { r.closed = true; return nil }

func lifecycleReader(mode int, value string) io.Reader {
	switch mode {
	case 0:
		return &lifecycleByteReader{Reader: bytes.NewReader([]byte(value))}
	case 1:
		return &lifecycleReadOnly{Reader: strings.NewReader(value)}
	default:
		return nil
	}
}

func lifecyclePreset(size, salt int) []byte {
	preset := make([]byte, size)
	for i := range preset {
		preset[i] = byte(i*29 + salt)
	}
	return preset
}

var lifecycleErrors = []error{nil, io.EOF, io.ErrUnexpectedEOF, fmt.Errorf("wrapped: %w", io.EOF), errors.New("reader error")}
var lifecycleProbes = []int{0, 1, 17, 1023, 32767}

func heldError(err error) int {
	for i, v := range lifecycleErrors {
		if err == v {
			return i
		}
	}
	panic(err)
}

func lifecycleNumbers[T ~int | ~byte](values ...T) string {
	text := make([]string, 0, len(values))
	for _, n := range values {
		text = append(text, strconv.Itoa(int(n)))
	}
	return strings.Join(text, ",")
}

func lifecycleBool(b bool) int {
	if b {
		return 1
	}
	return 0
}

func lifecycleReceipt(t *testing.T, f *decompressor, mode int, source io.Reader, oldBuffer *bufio.Reader) string {
	t.Helper()
	bufferID, buffered, bufferSize := 0, 0, 0
	if f.rBuf != nil {
		bufferID = 1
		if oldBuffer != nil && oldBuffer != f.rBuf {
			bufferID = 2
		}
		buffered, bufferSize = f.rBuf.Buffered(), f.rBuf.Size()
		if f.r != f.rBuf {
			t.Fatal("buffered source was not installed as the bit reader")
		}
		if mode == 2 && !reflect.ValueOf(f.rBuf).Elem().FieldByName("rd").IsNil() {
			t.Fatal("wrapper lost nil source")
		}
	}
	if mode == 0 && (f.rBuf != nil || f.r != source) {
		t.Fatal("Reader was not passed through")
	}
	if mode != 0 && f.rBuf == nil {
		t.Fatal("read-only source lacks a buffer")
	}
	if f.bits == nil || f.codebits == nil || len(f.dict.hist) != 32768 || cap(f.dict.hist) != 32768 {
		t.Fatal("missing decompressor scratch or window")
	}
	probe := make([]byte, 0, len(lifecycleProbes))
	for _, i := range lifecycleProbes {
		probe = append(probe, f.dict.hist[i])
	}
	step := reflect.ValueOf(f.step).Pointer() == reflect.ValueOf((*decompressor).nextBlock).Pointer()
	return strings.Join([]string{
		lifecycleNumbers(mode, bufferID, buffered, bufferSize), strconv.FormatBool(step),
		lifecycleNumbers(f.bits[2], f.codebits[3]), lifecycleNumbers(f.dict.rdPos, f.dict.wrPos, lifecycleBool(f.dict.full)),
		lifecycleNumbers(probe...), lifecycleNumbers(int(f.roffset), int(f.b), int(f.nb), f.stepState, lifecycleBool(f.final), heldError(f.err)),
		lifecycleNumbers(f.toRead...), lifecycleNumbers(f.buf[:]...), lifecycleNumbers(f.h1.min, f.h2.min, lifecycleBool(f.hl != nil), lifecycleBool(f.hd != nil)),
		lifecycleNumbers(f.copyLen, f.copyDist),
	}, ";")
}

func dirtyLifecycle(t *testing.T, c readerLifecycleFixture) *decompressor {
	t.Helper()
	f := NewReaderDict(lifecycleReader(c.Old, "old!"), lifecyclePreset(c.Length1, c.Salt1)).(*decompressor)
	if c.Old == 1 {
		if bytes, err := f.rBuf.Peek(1); err != nil || string(bytes) != "o" {
			t.Fatalf("read-only input: %q %v", bytes, err)
		}
	}
	f.bits[2], f.codebits[3] = 21, 25
	for j, i := range lifecycleProbes {
		f.dict.hist[i] = byte(131 + j)
	}
	f.roffset, f.b, f.nb, f.stepState, f.final, f.err = 17, 123456, 11, 4, true, lifecycleErrors[c.Status]
	f.toRead = []byte{1, 2}
	f.buf = [4]byte{4, 3, 2, 1}
	f.h1.min, f.h2.min = 7, 8
	f.hl, f.hd = &f.h1, &f.h2
	f.copyLen, f.copyDist = 300, 273
	f.step = func(*decompressor) {}
	return f
}

func checkSuffix(t *testing.T, f *decompressor, preset []byte) {
	t.Helper()
	selected := preset[max(0, len(preset)-32768):]
	if !bytes.Equal(f.dict.hist[:len(selected)], selected) {
		t.Fatal("preset suffix was not copied into the window")
	}
	if len(selected) > 0 {
		before := f.dict.hist[0]
		selected[0] ^= 255
		if f.dict.hist[0] != before {
			t.Fatal("window unexpectedly aliases the preset")
		}
	}
}

func checkNewLifecycleInput(t *testing.T, f *decompressor, mode int) {
	t.Helper()
	if mode == 1 {
		if got, err := f.rBuf.Peek(1); err != nil || string(got) != "n" {
			t.Fatalf("buffer retained previous source data: %q %v", got, err)
		}
	}
}

func readerLifecycleTrace(t *testing.T, c readerLifecycleFixture) []string {
	t.Helper()
	r := lifecycleReader(c.Old, "old!")
	fresh := NewReader(r).(*decompressor)
	if fixedHuffmanDecoder.min != 7 {
		t.Fatal("constructor did not initialize the fixed Huffman decoder")
	}
	normal := lifecycleReceipt(t, fresh, c.Old, r, nil)
	r = lifecycleReader(c.Old, "old!")
	dict := lifecyclePreset(c.Length1, c.Salt1)
	preset := NewReaderDict(r, dict).(*decompressor)
	loaded := lifecycleReceipt(t, preset, c.Old, r, nil)
	checkSuffix(t, preset, dict)

	changed := dirtyLifecycle(t, c)
	old := changed.rBuf
	r = lifecycleReader(c.Current, "new!")
	changed.makeReader(r)
	rebound := lifecycleReceipt(t, changed, c.Current, r, old)
	checkNewLifecycleInput(t, changed, c.Current)
	closeResult := changed.Close()
	switch r := r.(type) {
	case *lifecycleByteReader:
		if r.closed {
			t.Fatal("Close called the underlying reader")
		}
	case *lifecycleReadOnly:
		if r.closed {
			t.Fatal("Close called the underlying reader")
		}
	}

	reset := dirtyLifecycle(t, c)
	bits, codebits, window := reset.bits, reset.codebits, &reset.dict.hist[0]
	old = reset.rBuf
	dict = lifecyclePreset(c.Length2, c.Salt2)
	r = lifecycleReader(c.Current, "new!")
	if err := reset.Reset(r, dict); err != nil {
		t.Fatal(err)
	}
	if reset.bits != bits || reset.codebits != codebits || &reset.dict.hist[0] != window {
		t.Fatal("reset replaced retained storage")
	}
	observation := lifecycleReceipt(t, reset, c.Current, r, old)
	checkSuffix(t, reset, dict)
	checkNewLifecycleInput(t, reset, c.Current)
	return []string{normal, loaded, rebound, observation, strconv.Itoa(heldError(closeResult))}
}

func TestGoLeanReaderLifecycle(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_READER_LIFECYCLE"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	decoder := gob.NewDecoder(file)
	for i := 0; ; i++ {
		var c readerLifecycleFixture
		if err := decoder.Decode(&c); err != nil {
			if err == io.EOF {
				t.Logf("%d native reader lifecycle observations", i)
				return
			}
			t.Fatal(err)
		}
		got, want := readerLifecycleTrace(t, c), strings.Split(c.Want, "|")
		c.Want = ""
		for part, value := range got {
			if value != want[part] {
				t.Fatalf("case %d operation %d %+v: Go got %q, Lean predicted %q", i, part, c, value, want[part])
			}
		}
	}
}
