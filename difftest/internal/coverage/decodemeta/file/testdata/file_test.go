package decodemeta

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"internal/coverage"
	"internal/coverage/encodemeta"
	"internal/coverage/slicewriter"
	"io"
	"math/rand"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanDecodeMetaFile(t *testing.T) {
	f, err := os.Create(filepath.Join(t.TempDir(), "meta"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	names := []string{"m/a", "m/b", "é"}
	var blobs [][]byte
	for _, name := range names {
		builder, err := encodemeta.NewCoverageMetaDataBuilder(name, "pkg", "m")
		if err != nil {
			t.Fatal(err)
		}
		var w slicewriter.WriteSeeker
		if _, err := builder.Emit(&w); err != nil {
			t.Fatal(err)
		}
		blobs = append(blobs, w.BytesWritten())
	}
	wire := func(data []byte) string {
		parts := make([]string, len(data))
		for i, b := range data {
			parts[i] = strconv.Itoa(int(b))
		}
		return ":" + strings.Join(parts, ",")
	}
	var rows bytes.Buffer
	observe := func(hash [16]byte, mode, gran byte, indices []int, index int, view bool, plan int) {
		t.Helper()
		var output bytes.Buffer
		var selected [][]byte
		for _, i := range indices {
			selected = append(selected, blobs[i])
		}
		writer := encodemeta.NewCoverageMetaFileWriter("profile", &output)
		if err := writer.Write(hash, selected, coverage.CounterMode(mode), coverage.CounterGranularity(gran)); err != nil {
			t.Fatal(err)
		}
		data := output.Bytes()
		switch plan {
		case 1:
			data[0] = 255
		case 2:
			binary.LittleEndian.PutUint32(data[4:], 2)
		case 3:
			data = data[:20]
		case 4:
			if len(indices) > 0 {
				binary.LittleEndian.PutUint64(data[56:], uint64(len(data)+1))
			}
		}
		if err := f.Truncate(0); err != nil {
			t.Fatal(err)
		}
		if _, err := f.WriteAt(data, 0); err != nil {
			t.Fatal(err)
		}
		if _, err := f.Seek(0, io.SeekStart); err != nil {
			t.Fatal(err)
		}
		var mapped []byte
		if view {
			mapped = data
		}
		r, err := NewCoverageMetaFileReader(f, mapped)
		fmt.Fprint(&rows, index)
		for _, b := range data {
			fmt.Fprintf(&rows, " %d", b)
		}
		wantError := ""
		switch plan {
		case 1:
			wantError = "magic"
		case 2:
			wantError = "version"
		case 3:
			wantError = "header"
		case 4:
			if len(indices) > 0 {
				wantError = "offset"
			}
		}
		if wantError != "" {
			if err == nil || r != nil {
				t.Fatalf("expected %s error, got %v", wantError, err)
			}
			if plan == 3 && err != io.ErrUnexpectedEOF {
				t.Fatal(err)
			}
			fmt.Fprintf(&rows, "|%s\n", wantError)
			return
		}
		if err != nil {
			t.Fatal(err)
		}
		if r.NumPackages() != uint64(len(indices)) || byte(r.CounterMode()) != mode ||
			byte(r.CounterGranularity()) != gran || r.FileHash() != hash {
			t.Fatal("header fields differ")
		}
		fmt.Fprintf(&rows, "|%d,%d,%d%s ", r.NumPackages(), mode, gran, wire(hash[:]))
		buffer := make([]byte, 0, 128)
		payload, payloadErr := r.GetPackagePayload(uint32(index), buffer)
		decoder, again, decoderErr := r.GetPackageDecoder(uint32(index), buffer)
		if index >= len(indices) {
			if payloadErr == nil || decoderErr == nil || payload != nil || decoder != nil || again != nil {
				t.Fatal("expected index rejection")
			}
			rows.WriteString("index\n")
			return
		}
		want := selected[index]
		if payloadErr != nil || decoderErr != nil || !bytes.Equal(payload, want) || !bytes.Equal(again, want) ||
			decoder.PackagePath() != names[indices[index]] {
			t.Fatalf("wrong package decode: %v, %v", payloadErr, decoderErr)
		}
		if view && &payload[0] != &data[r.pkgOffsets[index]] || !view && &payload[0] != &buffer[:1][0] {
			t.Fatal("package payload did not reuse expected backing")
		}
		fmt.Fprintf(&rows, "%s%s\n", wire([]byte(decoder.PackagePath())), wire(payload))
	}
	for i := range 8 {
		observe([16]byte{byte(i)}, 2, 1, []int{2, 0}, i%3, i%2 == 0, i%5)
	}
	for _, seed := range []int64{17, 103, 2027} {
		random := rand.New(rand.NewSource(seed))
		for i := range 17000 {
			var hash [16]byte
			random.Read(hash[:])
			indices := make([]int, random.Intn(4))
			for j := range indices {
				indices[j] = random.Intn(len(names))
			}
			plan := 0
			if i%3 == 0 {
				plan = random.Intn(5)
			}
			observe(hash, byte(random.Uint32()), byte(random.Uint32()), indices, random.Intn(len(indices)+2), i%2 == 0, plan)
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_DECODEMETA_FILE_ROWS"), rows.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
}
