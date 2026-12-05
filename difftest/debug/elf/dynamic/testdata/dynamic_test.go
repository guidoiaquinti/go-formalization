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

type dynamicWord struct {
	tag   DynTag
	value uint64
}

func makeDynamicSection(kind SectionType, data []byte, size uint64) *Section {
	reader := io.NewSectionReader(bytes.NewReader(data), 0, int64(size))
	return &Section{
		SectionHeader: SectionHeader{Type: kind, Size: size},
		ReaderAt:      reader,
		sr:            reader,
	}
}

func dynamicResult[T any](items []T, err error) string {
	if err != nil {
		switch {
		case strings.HasPrefix(err.Error(), "non-string-valued tag "):
			return "!tag"
		case err.Error() == "length of dynamic section is not a multiple of dynamic entry size":
			return "!entry-size"
		case err.Error() == "section has invalid string table link":
			return "!link"
		case err == io.EOF || err == io.ErrUnexpectedEOF:
			return "!data"
		default:
			return "!unrecognized:" + err.Error()
		}
	}
	if len(items) == 0 && items != nil {
		return "!unexpected-empty-slice"
	}
	fields := make([]string, len(items))
	for i, item := range items {
		fields[i] = fmt.Sprint("#", item)
	}
	return "[" + strings.Join(fields, ",") + "]"
}

func TestGoLeanELFDynamic(t *testing.T) {
	file, err := os.Create(os.Getenv("GOLEAN_ELF_DYNAMIC"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	out := bufio.NewWriter(file)
	tags := []DynTag{DT_NULL, DT_NEEDED, DT_STRTAB, DT_SONAME, DT_RPATH, DT_RUNPATH, 999}
	strtab := []byte("\x00libalpha.so\x00libbeta.so\x00libgamma.so\x00unclosed")
	add := func(wide, little, mode int, tag DynTag, entries []dynamicWord) {
		t.Helper()
		var order interface {
			binary.ByteOrder
			binary.AppendByteOrder
		} = binary.BigEndian
		if little == 1 {
			order = binary.LittleEndian
		}
		class := ELFCLASS32
		var data []byte
		for _, word := range entries {
			if wide == 1 {
				data = order.AppendUint64(data, uint64(word.tag))
				data = order.AppendUint64(data, word.value)
			} else {
				data = order.AppendUint32(data, uint32(word.tag))
				data = order.AppendUint32(data, uint32(word.value))
			}
		}
		if wide == 1 {
			class = ELFCLASS64
		}
		if mode == 3 {
			data = append(data, 42)
		}
		f := File{FileHeader: FileHeader{Class: class, ByteOrder: order}}
		f.Sections = []*Section{
			makeDynamicSection(SHT_NULL, nil, 0),
			makeDynamicSection(SHT_STRTAB, strtab, uint64(len(strtab))),
		}
		if mode != 1 {
			length := uint64(len(data))
			if mode == 2 {
				length++
			}
			section := makeDynamicSection(SHT_DYNAMIC, data, length)
			section.Link = 1
			if mode == 4 {
				section.Link = 0
			}
			if mode == 5 {
				f.Sections[1] = makeDynamicSection(SHT_STRTAB, nil, 1)
			}
			f.Sections = append(f.Sections, section)
		}
		fmt.Fprintf(out, "%d %d %d %d %d", wide, little, mode, tag, len(data))
		for _, group := range [][]byte{data, strtab} {
			for _, b := range group {
				fmt.Fprintf(out, " %d", b)
			}
		}
		fmt.Fprintf(out, "\t%s | %s | %s\n", dynamicResult(f.DynString(tag)),
			dynamicResult(f.DynValue(tag)), dynamicResult(f.ImportedLibraries()))
	}
	for wide := range 2 {
		for little := range 2 {
			for mode := range 6 {
				for _, tag := range tags {
					add(wide, little, mode, tag, nil)
					add(wide, little, mode, tag, []dynamicWord{
						{tag, 1}, {DT_NEEDED, 13}, {DT_NULL, 0}, {tag, 0}, {tag, 36}, {tag, 9999},
					})
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 512))
		for range 16800 {
			entries := make([]dynamicWord, random.IntN(10))
			for i := range entries {
				value := uint64(random.IntN(48))
				if random.IntN(3) == 0 {
					value = random.Uint64()
				}
				entries[i] = dynamicWord{tags[random.IntN(len(tags))], value}
			}
			add(random.IntN(2), random.IntN(2), random.IntN(6), tags[random.IntN(len(tags))], entries)
		}
	}
	if err := out.Flush(); err != nil {
		t.Fatal(err)
	}
}
