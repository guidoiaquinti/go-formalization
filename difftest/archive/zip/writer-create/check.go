package main

import (
	"archive/zip"
	"bytes"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	name        string
	prior, fail bool
}
type archiveState struct {
	result          int
	compressorCalls int
	bytes           string
}

type testCompressor struct {
	io.Writer
	err error
}

func (c testCompressor) Close() error { return c.err }

func exercise(c fixture, create func(*zip.Writer) (io.Writer, error)) archiveState {
	var content bytes.Buffer
	w := zip.NewWriter(&content)
	failure := errors.New("fixture compressor")
	calls := 0
	w.RegisterCompressor(zip.Deflate, func(out io.Writer) (io.WriteCloser, error) {
		calls++
		return testCompressor{Writer: out}, nil
	})
	w.RegisterCompressor(zip.Store, func(out io.Writer) (io.WriteCloser, error) {
		return testCompressor{Writer: out}, nil
	})
	if c.prior {
		// A previous entry installs a compressor whose Close can fail before
		// CreateHeader touches the new header.
		w.RegisterCompressor(99, func(out io.Writer) (io.WriteCloser, error) {
			var err error
			if c.fail {
				err = failure
			}
			return testCompressor{Writer: out, err: err}, nil
		})
		_, err := w.CreateHeader(&zip.FileHeader{Name: "previous", Method: 99})
		if err != nil {
			panic(err)
		}
	}
	if !c.prior && c.fail {
		w.RegisterCompressor(zip.Deflate, func(io.Writer) (io.WriteCloser, error) {
			calls++
			return nil, failure
		})
	}
	out, err := create(w)
	result := 0
	switch {
	case err == failure:
		result = 1
	case err != nil && err.Error() == "zip: FileHeader.Name too long":
		result = 2
	case err != nil:
		panic(err)
	}
	if (out == nil) != (err != nil) {
		panic("unexpected return pair")
	}
	if out != nil && !strings.HasSuffix(c.name, "/") {
		if _, err := out.Write([]byte{0x34, 0x56}); err != nil {
			panic(err)
		}
	}
	if err := w.Close(); err != nil && err != failure {
		panic(err)
	}
	if err := w.Flush(); err != nil {
		panic(err)
	}
	return archiveState{result, calls, content.String()}
}

func compare(label string, rows []fixture) {
	var input bytes.Buffer
	expected := make([]string, len(rows))
	for i, c := range rows {
		reference := exercise(c, func(w *zip.Writer) (io.Writer, error) {
			return w.CreateHeader(&zip.FileHeader{Name: c.name, Method: zip.Deflate})
		})
		got := exercise(c, func(w *zip.Writer) (io.Writer, error) { return w.Create(c.name) })
		if reference != got {
			panic(fmt.Sprintf("%s row %d: Create disagrees with equivalent CreateHeader", label, i))
		}
		fmt.Fprint(&input, reference.result)
		fields := make([]string, len(c.name))
		for j, b := range []byte(c.name) {
			fields[j] = strconv.Itoa(int(b))
			fmt.Fprint(&input, " ", fields[j])
		}
		fmt.Fprintln(&input)
		expected[i] = fmt.Sprintf("%d:%d:%s", zip.Deflate, got.result, strings.Join(fields, ","))
	}
	for i, result := range check.LeanRows("godiff-zip-writer-create", len(rows), &input) {
		if result != expected[i] {
			panic(fmt.Sprintf("%s row %d: Lean %q Go %q", label, i, result, expected[i]))
		}
	}
	fmt.Printf("%s: %d rows\n", label, len(rows))
}

func main() {
	var boundaries []fixture
	for _, name := range []string{"", "one", "dir/", "nameé", "\xff", "a\x00b", "\\/", "duplicate", strings.Repeat("x", 65535), strings.Repeat("x", 65536)} {
		for mode := range 4 {
			boundaries = append(boundaries, fixture{name, mode&1 != 0, mode&2 != 0})
		}
	}
	compare("boundaries", boundaries)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for block := range 4 {
			rows := make([]fixture, 5000)
			for i := range rows {
				name := make([]byte, rng.Intn(26))
				rng.Read(name)
				if i%3 == 0 {
					name = append(name, '/')
				}
				rows[i] = fixture{string(name), rng.Intn(2) != 0, rng.Intn(2) != 0}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
}
