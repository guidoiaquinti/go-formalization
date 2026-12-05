package ld

import (
	"bufio"
	"bytes"
	"cmd/internal/sys"
	"fmt"
	"math/rand/v2"
	"os"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func outTextBytes(data []byte) string {
	strs := make([]string, len(data))
	for i, value := range data {
		strs[i] = strconv.Itoa(int(value))
	}
	return "[" + strings.Join(strs, ",") + "]"
}

func outTextPanic(call func()) (code int) {
	defer func() {
		if failure := recover(); failure != nil {
			if _, ok := failure.(runtime.Error); !ok {
				panic(failure)
			}
			code = 1
		}
	}()
	call()
	return 0
}

func TestGoLeanLinkerOutBufText(t *testing.T) {
	file, err := os.Create(os.Getenv("GOLEAN_LINKER_OUTBUF_TEXT"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	out := bufio.NewWriter(file)
	add := func(initial, text, pad []byte, positions [4]int, width, padded int) {
		t.Helper()
		buf := NewOutBuf(sys.ArchAMD64)
		if buf.Data() != nil {
			t.Fatal("empty heap unexpectedly returned an allocated slice")
		}
		_, _ = buf.Write(initial)
		buf.SeekSet(int64(positions[0]))
		original := bytes.Clone(text)
		length, err := buf.Write(original)
		if err != nil || length != len(text) || !bytes.Equal(original, text) {
			t.Fatal("Write did not return the full count or changed the source slice")
		}
		if len(original) > 0 {
			at := positions[0]
			original[0] ^= 0xff
			if buf.Data()[at] == original[0] {
				t.Fatal("Write retained source storage")
			}

		}
		first := buf.Offset()
		buf.SeekSet(int64(positions[1]))
		buf.WriteString(string(text))
		second := buf.Offset()
		buf.SeekSet(int64(positions[2]))
		panicN := outTextPanic(func() { buf.WriteStringN(string(text), width) })
		third := buf.Offset()
		buf.SeekSet(int64(positions[3]))
		panicPad := outTextPanic(func() { buf.WriteStringPad(string(text), padded, pad) })
		fourth := buf.Offset()
		data := buf.Data()
		before := outTextBytes(data)
		if len(data) > 0 {
			data[0] = 91
			if buf.heap[0] != 91 || &data[0] != &buf.heap[0] {
				t.Fatal("Data did not alias the heap")
			}
		}
		if buf.Offset() != fourth {
			t.Fatal("Data changed the cursor")
		}
		fmt.Fprintf(out, "%d %d %d %d %d %d %d %d %d", len(initial), positions[0], positions[1], positions[2], positions[3],
			width, padded, len(text), len(pad))
		for _, data := range [][]byte{initial, text, pad} {
			for _, b := range data {
				fmt.Fprintf(out, " %d", b)
			}
		}
		fmt.Fprintf(out, "\t%d|%d,%d,%d,%d|%d,%d|%s|%s\n", length, first, second, third, fourth, panicN, panicPad, before, outTextBytes(buf.Data()))
	}
	overlap := NewOutBuf(sys.ArchAMD64)
	_, _ = overlap.Write([]byte{1, 2, 3, 4})
	overlap.SeekSet(1)
	_, _ = overlap.Write(overlap.Data()[:3])
	if !slices.Equal(overlap.Data(), []byte{1, 1, 2, 3}) {
		t.Fatal("overlapping Write did not move the original bytes")
	}
	texts := []string{"", "a", "abc", "\x00\xff", "é"}
	for _, text := range texts {
		for _, width := range []int{-1, 0, 1, 3, 9} {
			for _, positions := range [][4]int{{0, 0, 0, 0}, {1, 2, 3, 4}, {8, 2, 12, 0}} {
				add([]byte{1, 2, 3}, []byte(text), []byte{31, 32}, positions, width, width+1)
			}
		}
	}
	add(nil, nil, nil, [4]int{}, 0, 0)
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		randomBytes := func(n int) []byte {
			data := make([]byte, n)
			for i := range data {
				data[i] = byte(random.Uint32())
			}
			return data
		}
		for range 20000 {
			var positions [4]int
			for i := range positions {
				positions[i] = random.IntN(21)
			}
			add(randomBytes(random.IntN(12)), randomBytes(random.IntN(12)), randomBytes(1+random.IntN(5)),
				positions, random.IntN(16)-1, random.IntN(16)-1)
		}
	}
	if err := out.Flush(); err != nil {
		t.Fatal(err)
	}
}
