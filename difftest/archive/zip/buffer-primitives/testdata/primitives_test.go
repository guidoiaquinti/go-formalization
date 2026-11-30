package zip

import (
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

type zipBufferFixture struct {
	Present     bool
	Length, Sub int
	Word        uint64
	Storage     []byte
	Want        [9]string
}

func bufferText(data []byte) string {
	cells := make([]string, len(data))
	for i, b := range data {
		cells[i] = strconv.Itoa(int(b))
	}
	return strings.Join(cells, ",")
}

func bufferDescription(data []byte) string {
	if data == nil {
		return "nil"
	}
	return fmt.Sprintf("%d:%d:%s", len(data), cap(data), bufferText(data))
}

func sameBufferOrigin(whole, view []byte, offset int) bool {
	return cap(view) == 0 || &whole[offset] == &view[:cap(view)][0]
}

func observeZipBuffer(c zipBufferFixture, tag int) (result string) {
	var backing []byte
	if c.Present {
		backing = make([]byte, len(c.Storage))
		copy(backing, c.Storage)
	}
	input := backing[:c.Length]
	read, write := readBuf(input), writeBuf(input)
	remaining := &input
	defer func() {
		if failure := recover(); failure != nil {
			err, ok := failure.(runtime.Error)
			if !ok || !strings.Contains(err.Error(), "out of range") {
				panic(failure)
			}
			result = "panic"
		}
		if !sameBufferOrigin(backing, *remaining, cap(backing)-cap(*remaining)) {
			panic("advanced slice lost its original backing")
		}
		result += "|" + bufferDescription(*remaining) + "|" + bufferText(backing)
	}()
	if tag < 5 {
		remaining = (*[]byte)(&read)
		var value uint64
		switch tag {
		case 0:
			value = uint64(read.uint8())
		case 1:
			value = uint64(read.uint16())
		case 2:
			value = uint64(read.uint32())
		case 3:
			value = read.uint64()
		case 4:
			prefix := read.sub(c.Sub)
			if !sameBufferOrigin(backing, prefix, 0) {
				panic("subslice lost its original backing")
			}
			return "sub:" + bufferDescription(prefix)
		}
		return fmt.Sprintf("value:%d", value)
	}
	remaining = (*[]byte)(&write)
	switch tag {
	case 5:
		write.uint8(uint8(c.Word))
	case 6:
		write.uint16(uint16(c.Word))
	case 7:
		write.uint32(uint32(c.Word))
	case 8:
		write.uint64(c.Word)
	}
	return "write"
}

func TestGoLeanBufferPrimitives(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_ZIP_BUFFER_PRIMITIVES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	decoder := gob.NewDecoder(file)
	for i := 0; ; i++ {
		var c zipBufferFixture
		if err := decoder.Decode(&c); err == io.EOF {
			t.Logf("pinned Go matched %d fixtures for each of nine ZIP buffer methods", i)
			return
		} else if err != nil {
			t.Fatal(err)
		}
		for tag, want := range c.Want {
			if got := observeZipBuffer(c, tag); got != want {
				t.Fatalf("fixture %d method %d: Go %q, Lean %q", i, tag, got, want)
			}
		}
	}
}
