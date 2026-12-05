package ld

import (
	"bufio"
	"bytes"
	"cmd/internal/sys"
	"cmd/link/internal/loader"
	"cmd/link/internal/sym"
	"fmt"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"
	"testing"
)

func symbolOutputBytes(data []byte) string {
	strs := make([]string, len(data))
	for i, value := range data {
		strs[i] = strconv.Itoa(int(value))
	}
	return "[" + strings.Join(strs, ",") + "]"
}

type outputSymbol struct {
	address int
	data    []byte
}

func expectedSymbolBlock(symbols []outputSymbol, start, size int, padding []byte) []byte {
	var result []byte
	end := start + size
	fill := func(count int) {
		for i := range count {
			result = append(result, padding[i%len(padding)])
		}
	}
	pos := start
	emitted := false
	for _, s := range symbols {
		if s.address < start {
			continue
		}
		endSym := s.address + len(s.data) + 1
		if endSym > end {
			break
		}
		fill(s.address - pos)
		result = append(result, s.data...)
		fill(1)
		emitted = true
		pos = endSym
	}
	if emitted {
		fill(end - pos)
	}
	return result
}

func TestGoLeanLinkerSymbolOutput(t *testing.T) {
	file, err := os.Create(os.Getenv("GOLEAN_LINKER_SYMBOL_OUTPUT"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	out := bufio.NewWriter(file)
	report := &loader.ErrorReporter{AfterErrorAction: func() { t.Fatal("linker rejected fixture") }}
	ldr := loader.NewLoader(0, report)
	writing := ldr.CreateSymForUpdate("writesym.fixture", 0)
	left := ldr.CreateSymForUpdate("block.left", 0)
	right := ldr.CreateSymForUpdate("block.right", 0)
	ctxt := &Link{Target: Target{Arch: sys.ArchAMD64}, Out: NewOutBuf(sys.ArchAMD64), loader: ldr}
	add := func(pos, symSize, generated, firstGap, secondGap, startMode, sizeMode, count int,
		padByte byte, src, other []byte) {
		t.Helper()
		writing.SetType(sym.SDATA)
		writing.SetSize(int64(symSize))
		writing.SetData(bytes.Clone(src))
		if generated == 1 {
			writing.SetData(nil)
		}
		ldr.SetIsGeneratedSym(writing.Sym(), generated == 1)
		buf := NewOutBuf(sys.ArchAMD64)
		_, _ = buf.Write([]byte{10, 11, 12, 13, 14, 15})
		buf.SeekSet(int64(pos))
		window := buf.WriteSym(ldr, writing.Sym())
		retained := 0
		loaded := ldr.Data(writing.Sym())
		if generated == 0 && loaded != nil {
			t.Fatal("ordinary symbol retained loader bytes")
		}
		if len(loaded) > 0 {
			retained = 1
		}
		if len(window) > 0 && &window[0] != &buf.heap[pos] {
			t.Fatal("WriteSym window does not alias output")
		}
		if generated == 1 && len(window) > 0 && &window[0] != &ldr.Data(writing.Sym())[0] {
			t.Fatal("generated symbol data does not alias the returned window")
		}

		s1 := outputSymbol{100 + firstGap, src}
		s2 := outputSymbol{s1.address + len(src) + 1 + secondGap, other}
		symbols := []outputSymbol{s1, s2}[:count]
		syms := []loader.Sym{left.Sym(), right.Sym()}[:count]
		start := 100
		if startMode == 1 && count == 2 {
			start = s2.address
		}
		end := s2.address + len(other) + 1 + sizeMode
		if sizeMode == 0 && count == 2 && startMode == 0 {
			end = s2.address
		}
		blockSize := end - start
		load := func(kind sym.SymKind) {
			for i, builder := range []*loader.SymbolBuilder{left, right}[:count] {
				s := symbols[i]
				builder.SetType(kind)
				builder.SetValue(int64(s.address))
				builder.SetSize(int64(len(s.data) + 1))
				builder.SetData(bytes.Clone(s.data))
			}
		}
		load(sym.STEXT)
		ctxt.Textp = syms
		code := NewOutBuf(sys.ArchAMD64)
		padding := []byte{padByte, 99}
		CodeblkPad(ctxt, code, int64(start), int64(blockSize), padding)
		if expected := expectedSymbolBlock(symbols, start, blockSize, padding); !bytes.Equal(code.Data(), expected) || code.Offset() != int64(len(expected)) {
			t.Fatalf("CodeblkPad returned %v at %d, want %v", code.Data(), code.Offset(), expected)
		}
		load(sym.SDATA)
		ctxt.datap = syms
		data := DatblkBytes(ctxt, int64(start), int64(blockSize))
		expectedData := make([]byte, blockSize)
		copy(expectedData, expectedSymbolBlock(symbols, start, blockSize, []byte{0}))
		if !bytes.Equal(data, expectedData) {
			t.Fatalf("DatblkBytes returned %v, want %v", data, expectedData)
		}
		fmt.Fprintf(out, "%d %d %d %d %d %d %d %d %d %d", pos, symSize, generated, firstGap, secondGap, start, blockSize,
			count, padByte, len(src))
		for _, data := range [][]byte{src, other} {
			for _, b := range data {
				fmt.Fprintf(out, " %d", b)
			}
		}
		fmt.Fprintf(out, "\t%d:%s:%s:%d|%d:%s|%s\n", buf.Offset(), symbolOutputBytes(buf.Data()), symbolOutputBytes(window), retained,
			code.Offset(), symbolOutputBytes(code.Data()), symbolOutputBytes(data))
	}
	for pos := range 8 {
		for generated := range 2 {
			for count := range 3 {
				for mode := range 4 {
					add(pos, mode, generated, 3, 2, mode%2, mode, count, 17, []byte{1, 2}, []byte{3, 4, 5})
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		data := func(n int) []byte {
			result := make([]byte, n)
			for i := range result {
				result[i] = byte(random.Uint32())
			}
			return result
		}
		for range 20000 {
			src, other := data(random.IntN(7)), data(random.IntN(7))
			generated := random.IntN(2)
			size := len(src) + random.IntN(5)
			add(random.IntN(9), size, generated, random.IntN(6), random.IntN(6), random.IntN(2), random.IntN(6),
				random.IntN(3), byte(random.Uint32()), src, other)
		}
	}
	if err := out.Flush(); err != nil {
		t.Fatal(err)
	}
}
