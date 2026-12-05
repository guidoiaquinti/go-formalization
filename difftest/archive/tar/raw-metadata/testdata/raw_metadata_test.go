package tar

import (
	"bufio"
	"errors"
	"fmt"
	"hash/fnv"
	"math/rand/v2"
	"os"
	"strings"
	"testing"
)

var rawMetadataSinkError = errors.New("scripted metadata sink")

type rawMetadataSink struct {
	fail, partial int
	events        []string
}

func (s *rawMetadataSink) Write(data []byte) (int, error) {
	n := len(data)
	var err error
	if len(s.events)+1 == s.fail {
		n = min(n, s.partial)
		err = rawMetadataSinkError
	}
	h := fnv.New64a()
	h.Write(data)
	s.events = append(s.events, fmt.Sprintf("%d:%d:%d", len(data), n, h.Sum64()))
	return n, err
}

func rawMetadataStatus(err error) string {
	switch err {
	case nil:
		return "ok"
	case rawMetadataSinkError:
		return "sink"
	case ErrHeader:
		return "header"
	case ErrWriteTooLong:
		return "too-long"
	}
	if strings.HasPrefix(err.Error(), "archive/tar: missed writing ") {
		return "missed"
	}
	return "unexpected:" + err.Error()
}

func rawMetadataResult(w *Writer, s *rawMetadataSink, err error) string {
	return fmt.Sprintf("%s:%s:%d:%d[%s]", rawMetadataStatus(err), rawMetadataStatus(w.err),
		w.curr.logicalRemaining(), w.pad, strings.Join(s.events, ","))
}

func TestGoLeanTarRawMetadata(t *testing.T) {
	file, err := os.Create(os.Getenv("GOLEAN_TAR_RAW_METADATA"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	out := bufio.NewWriter(file)
	add := func(pending, pad, fail, partial, size, mode, variant int) {
		newWriter := func() (*Writer, *rawMetadataSink) {
			sink := &rawMetadataSink{fail: fail, partial: partial}
			w := NewWriter(sink)
			w.curr = &regFileWriter{w: sink, nb: int64(pending)}
			w.pad = int64(pad)
			return w, sink
		}
		rawWriter, rawSink := newWriter()
		var raw block
		for i := range raw {
			raw[i] = byte(variant + 1)
		}
		rawFlag, fileFlag := byte(TypeReg), byte(TypeXHeader)
		if variant%2 == 1 {
			rawFlag, fileFlag = TypeDir, TypeDir
		}
		rawErr := rawWriter.writeRawHeader(&raw, int64(size), rawFlag)

		fileWriter, fileSink := newWriter()
		format := [...]Format{formatV7, FormatPAX, FormatGNU}[variant%3]
		data := strings.Repeat(string(byte(variant+65)), size)
		fileErr := fileWriter.writeRawFile("dir/file", data, fileFlag, format)

		paxWriter, paxSink := newWriter()
		header := Header{Name: "dir/file", Typeflag: TypeReg, Mode: int64(variant), Size: int64(size)}
		var records map[string]string
		switch mode {
		case 1, 3:
			records = map[string]string{"z": strings.Repeat("v", size), "a": "first"}
		case 4:
			records = map[string]string{"invalid=key": "value"}
		}
		if mode == 2 || mode == 3 {
			header.Typeflag = TypeXGlobalHeader
		}
		if mode == 2 {
			header.Name = ""
		}
		paxErr := paxWriter.writePAXHeader(&header, records)
		fmt.Fprintf(out, "%d %d %d %d %d %d %d\t%s | %s | %s\n", pending, pad, fail, partial, size, mode, variant,
			rawMetadataResult(rawWriter, rawSink, rawErr), rawMetadataResult(fileWriter, fileSink, fileErr),
			rawMetadataResult(paxWriter, paxSink, paxErr))
	}
	for pending := range 2 {
		for _, pad := range []int{0, 1, 511} {
			for fail := range 6 {
				for _, size := range []int{0, 1, 90, 511, 512} {
					for mode := range 5 {
						add(pending, pad, fail, size/2, size, mode, (size+mode)%6)
					}
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 512))
		for range 16800 {
			pending := 0
			if random.IntN(10) == 0 {
				pending = random.IntN(8)
			}
			add(pending, random.IntN(512), random.IntN(7), random.IntN(513),
				random.IntN(513), random.IntN(5), random.IntN(6))
		}
	}
	if err := out.Flush(); err != nil {
		t.Fatal(err)
	}
}
