package zip

import (
	"bufio"
	"bytes"
	"compress/flate"
	"fmt"
	"io"
	"os"
	"reflect"
	"strings"
	"testing"
)

type goleanInitBuffer struct {
	bytes.Buffer
	closes int
}

func (b *goleanInitBuffer) Close() error {
	b.closes++
	return nil
}

func TestGoLeanZipRegisterInit(t *testing.T) {
	// No test mutates package registries before this isolated test. The
	// Go runtime has already executed archive/zip's package initializer.
	count := 0
	compressors.Range(func(k, v any) bool {
		key, ok := k.(uint16)
		comp, typed := v.(Compressor)
		if !ok || !typed || comp == nil || key != Store && key != Deflate {
			t.Fatalf("unexpected initial compressor key %v value %T", k, v)
		}
		count++
		return true
	})
	if count != 2 {
		t.Fatalf("initial compressor count %d", count)
	}
	count = 0
	decompressors.Range(func(k, v any) bool {
		key, ok := k.(uint16)
		dec, typed := v.(Decompressor)
		if !ok || !typed || dec == nil || key != Store && key != Deflate {
			t.Fatalf("unexpected initial decompressor key %v value %T", k, v)
		}
		count++
		return true
	})
	if count != 2 {
		t.Fatalf("initial decompressor count %d", count)
	}
	if reflect.ValueOf(decompressor(Store)).Pointer() != reflect.ValueOf(io.NopCloser).Pointer() ||
		reflect.ValueOf(decompressor(Deflate)).Pointer() != reflect.ValueOf(newFlateReader).Pointer() {
		t.Fatal("initializer selected different decompressor functions")
	}
	file, err := os.Open(os.Getenv("GOLEAN_ZIP_REGISTER_INIT"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	for i := 0; i < 65536; i++ {
		if !scanner.Scan() {
			t.Fatalf("missing Lean result for method %d: %v", i, scanner.Err())
		}
		comp, dec := compressor(uint16(i)), decompressor(uint16(i))
		var receipt string
		switch uint16(i) {
		case Store, Deflate:
			if comp == nil || dec == nil {
				t.Fatalf("missing callback at method %d", i)
			}
			receipt = goleanObserveZipInit(t, uint16(i), comp, dec)
		default:
			if comp != nil || dec != nil {
				t.Fatalf("unexpected registered method %d", i)
			}
			receipt = "0:0"
		}
		if want := scanner.Text(); receipt != want {
			t.Fatalf("method %d, Go %q Lean %q", i, receipt, want)
		}
	}
	if scanner.Scan() || scanner.Err() != nil {
		t.Fatalf("unexpected trailing read: %q, %v", scanner.Text(), scanner.Err())
	}
}

func goleanObserveZipInit(t *testing.T, method uint16, comp Compressor, dec Decompressor) string {
	t.Helper()
	for _, data := range [][]byte{nil, {0xff, 0, 0x80}, []byte(strings.Repeat("alphabet of bytes", 5000))} {
		var sink goleanInitBuffer
		writer, err := comp(&sink)
		if err != nil {
			t.Fatal(err)
		}
		if method == Store {
			wrapper, ok := writer.(*nopCloser)
			if !ok || wrapper.Writer != &sink {
				t.Fatal("store compressor changed writer identity")
			}
		} else if fl, ok := writer.(*pooledFlateWriter); !ok || fl.fw == nil {
			t.Fatal("deflate compressor did not construct a live pooled writer")
		}
		if n, err := writer.Write(data); err != nil || n != len(data) {
			t.Fatalf("write %d, %v", n, err)
		}
		if err := writer.Close(); err != nil || sink.closes != 0 {
			t.Fatalf("close %v, underlying calls %d", err, sink.closes)
		}
		if method == Store {
			if !bytes.Equal(sink.Bytes(), data) {
				t.Fatal("store compressor changed input bytes")
			}
		} else {
			var expected bytes.Buffer
			reference, err := flate.NewWriter(&expected, 5)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := reference.Write(data); err != nil {
				t.Fatal(err)
			}
			if err := reference.Close(); err != nil || !bytes.Equal(expected.Bytes(), sink.Bytes()) {
				t.Fatalf("deflate stream differs from level 5: %v", err)
			}
		}
		reader := dec(&sink)
		if method == Deflate {
			if fl, ok := reader.(*pooledFlateReader); !ok || fl.fr == nil {
				t.Fatal("deflate callback did not create a live pooled reader")
			}
		}
		if got, err := io.ReadAll(reader); err != nil || !bytes.Equal(got, data) {
			t.Fatalf("round trip method %d yielded %d bytes, %v", method, len(got), err)
		}
		if err := reader.Close(); err != nil || sink.closes != 0 {
			t.Fatal("decompressor closed the supplied reader")
		}
	}
	if method == Store {
		return fmt.Sprint(1, ":", 3)
	}
	return "2:4"
}
