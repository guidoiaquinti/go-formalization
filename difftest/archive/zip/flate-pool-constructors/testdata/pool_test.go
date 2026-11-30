package zip

import (
	"bytes"
	"compress/flate"
	"encoding/gob"
	"errors"
	"fmt"
	"io"
	"os"
	"runtime"
	"runtime/debug"
	"sync"
	"testing"
)

type goleanFlateConstructorFixture struct {
	Writer, Pool, ResetFailure int
	Data                       []byte
	Want                       string
}

type goleanResetProbe struct {
	source          io.Reader
	calls           int
	wrongDictionary bool
	err             error
}

func (p *goleanResetProbe) Read(b []byte) (int, error) { return p.source.Read(b) }
func (p *goleanResetProbe) Close() error               { return nil }
func (p *goleanResetProbe) Reset(source io.Reader, dict []byte) error {
	p.source = source
	p.calls++
	p.wrongDictionary = dict != nil
	return p.err
}

func goleanCompress(t *testing.T, w *flate.Writer, output *bytes.Buffer, data []byte) []byte {
	t.Helper()
	output.Reset()
	w.Reset(output)
	if n, err := w.Write(data); n != len(data) || err != nil {
		t.Fatalf("compressor write: %d, %v", n, err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return output.Bytes()
}

func TestGoLeanFlatePoolConstructors(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_ZIP_FLATE_CONSTRUCTORS"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	// A single P and fixture-controlled GC make serial Put/Get observations
	// stable. TestInPackage runs only this test in its own subprocess.
	procs := runtime.GOMAXPROCS(1)
	defer runtime.GOMAXPROCS(procs)
	gc := debug.SetGCPercent(-1)
	defer debug.SetGCPercent(gc)
	defer func() { flateReaderPool = sync.Pool{}; flateWriterPool = sync.Pool{} }()
	pooled, _ := flate.NewWriter(io.Discard, 1)
	reference1, _ := flate.NewWriter(io.Discard, 1)
	reference5, _ := flate.NewWriter(io.Discard, 5)
	var referenceOutput bytes.Buffer
	decoder := gob.NewDecoder(file)
	for i := 0; ; i++ {
		var c goleanFlateConstructorFixture
		if err := decoder.Decode(&c); err == io.EOF {
			return
		} else if err != nil {
			t.Fatal(err)
		}
		if i%500 == 0 {
			runtime.GC()
		}
		var got string
		if c.Writer == 0 {
			flateReaderPool = sync.Pool{}
			probe := &goleanResetProbe{source: bytes.NewReader([]byte("stale source"))}
			if c.ResetFailure != 0 {
				probe.err = errors.New("fixture reset failure")
			}
			input := bytes.NewReader(c.Data)
			switch c.Pool {
			case 1:
				flateReaderPool.Put(42)
			case 2:
				flateReaderPool.Put(probe)
			default:
				input.Reset(goleanCompress(t, reference5, &referenceOutput, c.Data))
			}
			if c.Pool == 1 {
				input.Reset(goleanCompress(t, reference5, &referenceOutput, c.Data))
			}
			result := newFlateReader(input).(*pooledFlateReader)
			bytesRead, err := io.ReadAll(result.fr)
			if err != nil || !bytes.Equal(bytesRead, c.Data) {
				t.Fatalf("row %d: reader bytes %x, error %v", i, bytesRead, err)
			}
			reused := result.fr == probe
			if reused && (probe.source != input || probe.wrongDictionary) {
				t.Fatalf("row %d: incorrect reset arguments", i)
			}
			if err := result.fr.Close(); err != nil {
				t.Fatal(err)
			}
			got = fmt.Sprintf("%t:%d", reused, probe.calls)
		} else {
			flateWriterPool = sync.Pool{}
			var staleOutput, output bytes.Buffer
			pooled.Reset(&staleOutput)
			switch c.Pool {
			case 1:
				flateWriterPool.Put(42)
			case 2:
				flateWriterPool.Put(pooled)
			}
			result := newFlateWriter(&output).(*pooledFlateWriter)
			reused := result.fw == pooled
			level := 0
			w := reference1
			if !reused {
				level = 5
				w = reference5
			}
			expected := goleanCompress(t, w, &referenceOutput, c.Data)
			if n, err := result.fw.Write(c.Data); n != len(c.Data) || err != nil {
				t.Fatalf("row %d: write %d, %v", i, n, err)
			}
			if err := result.fw.Close(); err != nil {
				t.Fatal(err)
			}
			if staleOutput.Len() != 0 || !bytes.Equal(output.Bytes(), expected) {
				t.Fatalf("row %d: writer did not target new sink or did not match level", i)
			}
			got = fmt.Sprintf("%t:%d", reused, level)
		}
		if got != c.Want {
			t.Fatalf("row %d: Go %s, Lean %s", i, got, c.Want)
		}
	}
}
