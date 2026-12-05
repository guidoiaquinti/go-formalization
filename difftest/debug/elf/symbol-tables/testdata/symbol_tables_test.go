package elf

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"strings"
	"testing"
)

type symbolOrder interface {
	binary.ByteOrder
	binary.AppendByteOrder
}

type tableSymbol struct {
	nameOffset  uint32
	info, other byte
	section     uint16
	value, size uint64
}

func makeSymbolSection(kind SectionType, data []byte) *Section {
	reader := io.NewSectionReader(bytes.NewReader(data), 0, int64(len(data)))
	return &Section{
		SectionHeader: SectionHeader{Type: kind, Size: uint64(len(data))},
		ReaderAt:      reader, sr: reader,
	}
}

func appendSymbol(data []byte, word tableSymbol, wide bool, order symbolOrder) []byte {
	data = order.AppendUint32(data, word.nameOffset)
	if wide {
		data = append(data, word.info, word.other)
		data = order.AppendUint16(data, word.section)
		data = order.AppendUint64(data, word.value)
		return order.AppendUint64(data, word.size)
	}
	data = order.AppendUint32(data, uint32(word.value))
	data = order.AppendUint32(data, uint32(word.size))
	data = append(data, word.info, word.other)
	return order.AppendUint16(data, word.section)
}

func symbolTable(mode int, symbols []tableSymbol, wide bool, order symbolOrder) []byte {
	switch mode {
	case 1:
		return nil
	case 2:
		return []byte{}
	}
	table := appendSymbol(nil, tableSymbol{}, wide, order)
	if mode == 0 {
		for _, word := range symbols {
			table = appendSymbol(table, word, wide, order)
		}
	}
	return table
}

func symbolRows(t *testing.T, mode int, wide bool, words []tableSymbol, syms []Symbol, err error) string {
	t.Helper()
	if mode == 1 || mode == 2 {
		if err != ErrNoSymbols || syms != nil {
			t.Fatalf("absent or empty table returned %v, %v", syms, err)
		}
		return "!no-symbols"
	}
	if err != nil || syms == nil {
		t.Fatalf("present table returned %v, %v", syms, err)
	}
	if mode != 0 {
		words = nil
	}
	if len(words) != len(syms) {
		t.Fatalf("enumerated %d symbols, expected %d", len(syms), len(words))
	}
	names := map[uint32]string{0: "", 1: "alpha", 7: "beta", 12: "gamma"}
	rows := make([]string, len(syms))
	for i, s := range syms {
		w := words[i]
		value, size := w.value, w.size
		if !wide {
			value, size = uint64(uint32(value)), uint64(uint32(size))
		}
		want := Symbol{Name: names[w.nameOffset], Info: w.info, Other: w.other, Section: SectionIndex(w.section), Value: value, Size: size}
		if s != want {
			t.Fatalf("symbol %d: %+v, want %+v", i, s, want)
		}
		rows[i] = fmt.Sprintf("%s:%d:%d:%d:%d:%d", s.Name, s.Info, s.Other, s.Section, s.Value, s.Size)
	}
	return "[" + strings.Join(rows, ",") + "]"
}

func TestGoLeanELFSymbolTables(t *testing.T) {
	file, err := os.Create(os.Getenv("GOLEAN_ELF_SYMBOL_TABLES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	out := bufio.NewWriter(file)
	stringsData := []byte("\x00alpha\x00beta\x00gamma\x00")
	add := func(wide, little, staticMode, dynamicMode int, first, second []tableSymbol) {
		t.Helper()
		var order symbolOrder = binary.BigEndian
		if little == 1 {
			order = binary.LittleEndian
		}
		class := ELFCLASS32
		if wide == 1 {
			class = ELFCLASS64
		}
		static := symbolTable(staticMode, first, wide == 1, order)
		dynamic := symbolTable(dynamicMode, second, wide == 1, order)
		f := File{FileHeader: FileHeader{Class: class, ByteOrder: order}}
		f.Sections = []*Section{
			makeSymbolSection(SHT_NULL, nil),
			makeSymbolSection(SHT_STRTAB, stringsData),
		}
		for _, spec := range []struct {
			kind SectionType
			data []byte
		}{{SHT_SYMTAB, static}, {SHT_DYNSYM, dynamic}} {
			if spec.data != nil {
				section := makeSymbolSection(spec.kind, spec.data)
				section.Link = 1
				f.Sections = append(f.Sections, section)
			}
		}
		length := func(data []byte) int {
			if data == nil {
				return -1
			}
			return len(data)
		}
		fmt.Fprintf(out, "%d %d %d %d", wide, little, length(static), length(dynamic))
		for _, data := range [][]byte{static, dynamic, stringsData} {
			for _, b := range data {
				fmt.Fprintf(out, " %d", b)
			}
		}
		a, ae := f.Symbols()
		b, be := f.DynamicSymbols()
		fmt.Fprintf(out, "\t%s | %s\n", symbolRows(t, staticMode, wide == 1, first, a, ae),
			symbolRows(t, dynamicMode, wide == 1, second, b, be))
	}
	first := []tableSymbol{{1, 0x11, 0, 0xfff1, 0x1234567887654321, 0x0123456789abcdef}, {7, 0x22, 3, 0, 0, 0}}
	second := []tableSymbol{{12, 0x12, 2, 0xfff1, 99, 2}, {0, 0x10, 0, 0, 0, 0}}
	for wide := range 2 {
		for little := range 2 {
			for staticMode := range 4 {
				for dynamicMode := range 4 {
					add(wide, little, staticMode, dynamicMode, first, second)
				}
			}
		}
	}
	nameOffsets := []uint32{0, 1, 7, 12}
	sections := []uint16{0, 0xfff1}
	info := []byte{0x10, 0x11, 0x12, 0x21, 0x22}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		words := func() []tableSymbol {
			list := make([]tableSymbol, 1+random.IntN(4))
			for i := range list {
				list[i] = tableSymbol{nameOffsets[random.IntN(len(nameOffsets))], info[random.IntN(len(info))],
					byte(random.IntN(4)), sections[random.IntN(len(sections))], random.Uint64(), random.Uint64()}
			}
			return list
		}
		for range 20000 {
			staticMode, dynamicMode := 0, 0
			if random.IntN(4) == 0 {
				staticMode = random.IntN(4)
			}
			if random.IntN(4) == 0 {
				dynamicMode = random.IntN(4)
			}
			add(random.IntN(2), random.IntN(2), staticMode, dynamicMode, words(), words())
		}
	}
	if err := out.Flush(); err != nil {
		t.Fatal(err)
	}
}
