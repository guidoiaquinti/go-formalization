package jsontext

import (
	"bytes"
	"encoding/gob"
	"encoding/json/internal/jsonflags"
	"encoding/json/internal/jsonopts"
	"fmt"
	"io"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
)

type goLeanBufferFixture struct {
	Base                                 int64
	Pos, Length, First, Last, Peek, Mode int
	Nil                                  bool
	Backing                              []byte
	MaxValue, Scratch                    int
	Presence, Values                     uint64
	ByteLimit                            int64
	Depth                                int
	Want                                 string
}

func goLeanBufferWire(data []byte) string {
	fields := make([]string, len(data))
	for i, b := range data {
		fields[i] = strconv.Itoa(int(b))
	}
	return strings.Join(fields, ",")
}

func goLeanView(t *testing.T, storage, view []byte) string {
	t.Helper()
	origin := "-"
	if cap(view) > 0 {
		found := false
		for i := range storage {
			if &view[:1][0] == &storage[i] {
				origin = strconv.Itoa(i)
				found = true
				break
			}
		}
		if !found {
			t.Fatal("view does not share buffer storage")
		}
	}
	return fmt.Sprintf("%t,%s,%d,%s", view == nil, origin, cap(view), goLeanBufferWire(view))
}

func goLeanOptions(t *testing.T, typed Options, wanted *jsonopts.Struct, slot int) string {
	t.Helper()
	got, ok := typed.(*jsonopts.Struct)
	if !ok || got != wanted {
		t.Fatalf("expected a pointer to the embedded options, got %T", typed)
	}
	return fmt.Sprintf("%d,%d,%d,%d,%d", slot, got.Flags.Presence, got.Flags.Values, got.ByteLimit, got.DepthLimit)
}

func TestGoLeanBufferViews(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_JSON_BUFFER_VIEWS"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	decoder := gob.NewDecoder(file)
	for n := 0; ; n++ {
		var r goLeanBufferFixture
		if err := decoder.Decode(&r); err != nil {
			if err != io.EOF || n == 0 {
				t.Fatalf("row %d: %v", n, err)
			}
			break
		}
		storage := slices.Clone(r.Backing)
		if !r.Nil && storage == nil {
			storage = []byte{}
		}
		var reader io.Reader
		switch r.Mode {
		case 1:
			reader = bytes.NewBuffer(nil)
		case 2:
			reader = strings.NewReader("")
		}
		buf := storage[:r.Length:len(storage)]
		options := jsonopts.Struct{Flags: jsonflags.Flags{Presence: r.Presence, Values: r.Values},
			CoderValues: jsonopts.CoderValues{ByteLimit: r.ByteLimit, DepthLimit: r.Depth}}
		d := Decoder{s: decoderState{decodeBuffer: decodeBuffer{buf: buf, baseOffset: r.Base, prevStart: r.First,
			prevEnd: r.Last, peekPos: r.Peek, rd: reader}, Struct: options}}
		oldScratch := make([]byte, 0, r.Scratch)
		e := Encoder{s: encoderState{encodeBuffer: encodeBuffer{Buf: buf, baseOffset: r.Base, maxValue: r.MaxValue,
			availBuffer: oldScratch}, Struct: options}}
		read, write := &d.s.decodeBuffer, &e.s.encodeBuffer
		previous := goLeanView(t, storage, read.previousBuffer())
		unread := goLeanView(t, storage, read.unreadBuffer())
		token := goLeanView(t, storage, read.PreviousTokenOrValue())
		decoderUnread := goLeanView(t, storage, d.UnreadBuffer())
		unflushed := goLeanView(t, storage, write.unflushedBuffer())
		scratch := e.AvailableBuffer()
		if len(scratch) != 0 || cap(scratch) == 0 || &scratch[:1][0] != &e.s.availBuffer[:1][0] {
			t.Fatalf("row %d: unexpected scratch view", n)
		}
		for i := range storage {
			if &scratch[:1][0] == &storage[i] {
				t.Fatalf("row %d: scratch aliases encoded storage", n)
			}
		}
		reused := r.Scratch > 0 && &scratch[:1][0] == &oldScratch[:1][0]
		cloned := *read
		innerStorage := slices.Clone(storage)
		if !r.Nil && innerStorage == nil {
			innerStorage = []byte{}
		}
		cloned.buf = innerStorage[:r.Length:len(innerStorage)]
		cloned.invalidatePreviousRead()
		got := strings.Join([]string{
			fmt.Sprintf("%d,%d,%s", cloned.prevStart, cloned.prevEnd, goLeanBufferWire(innerStorage)),
			strconv.FormatBool(read.needMore(r.Pos)), strconv.FormatInt(read.offsetAt(r.Pos), 10),
			strconv.FormatInt(read.previousOffsetStart(), 10), strconv.FormatInt(read.previousOffsetEnd(), 10),
			previous, unread, token, strconv.FormatInt(d.InputOffset(), 10), decoderUnread,
			strconv.FormatInt(write.offsetAt(r.Pos), 10), strconv.FormatInt(write.previousOffsetEnd(), 10),
			unflushed, strconv.FormatInt(e.OutputOffset(), 10), fmt.Sprintf("%d,%t", cap(scratch), reused),
			goLeanOptions(t, d.Options(), &d.s.Struct, 0), goLeanOptions(t, d.s.options(), &d.s.Struct, 0),
			goLeanOptions(t, e.Options(), &e.s.Struct, 1), goLeanOptions(t, e.s.options(), &e.s.Struct, 1),
		}, "|")
		if got != r.Want {
			t.Fatalf("row %d %+v: Go %q", n, r, got)
		}
	}
}
