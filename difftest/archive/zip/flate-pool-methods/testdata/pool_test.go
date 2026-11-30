package zip

import (
	"bytes"
	"encoding/gob"
	"errors"
	"io"
	"os"
	"testing"
)

type goleanPoolFixture struct {
	Writer, Live                     int
	ReadCount, ReadError, CloseError int
	Data                             []byte
}

type goleanPoolReceipt struct {
	Fixture                           goleanPoolFixture
	Count, OperationError, CloseError int
	CloseCalled, Retained, Remaining  bool
}

var goleanPoolFailure = errors.New("fixture delegate failure")

type goleanPoolReader struct {
	f             goleanPoolFixture
	reads, closes int
}

func (r *goleanPoolReader) Read(p []byte) (int, error) {
	r.reads++
	n := copy(p, r.f.Data[:r.f.ReadCount])
	if r.f.ReadError != 0 {
		return n, goleanPoolFailure
	}
	return n, nil
}

func (r *goleanPoolReader) Close() error {
	r.closes++
	if r.f.CloseError != 0 {
		return goleanPoolFailure
	}
	return nil
}

type goleanPoolSink struct {
	failed bool
	calls  int
}

func (s *goleanPoolSink) Write(p []byte) (int, error) {
	s.calls++
	if s.failed {
		return 0, goleanPoolFailure
	}
	return len(p), nil
}

func goleanPoolError(t *testing.T, err error, closedMessage string) int {
	t.Helper()
	switch {
	case err == nil:
		return 0
	case err == goleanPoolFailure:
		return 2
	case closedMessage != "" && err.Error() == closedMessage:
		return 1
	default:
		t.Fatalf("unexpected error %v", err)
	}
	return -1
}

func observeGoleanPoolRead(t *testing.T, f goleanPoolFixture) goleanPoolReceipt {
	t.Helper()
	var w pooledFlateReader
	delegate := &goleanPoolReader{f: f}
	if f.Live != 0 {
		w.fr = delegate
	}
	p := make([]byte, len(f.Data))
	n, err := w.Read(p)
	opError := goleanPoolError(t, err, "Read after Close")
	if delegate.reads != f.Live || !bytes.Equal(p[:n], f.Data[:n]) {
		t.Fatal("reader did not propagate input or count")
	}
	retained := w.fr != nil
	closeError := goleanPoolError(t, w.Close(), "")
	remaining := w.fr != nil
	if err := w.Close(); err != nil || delegate.closes != f.Live {
		t.Fatalf("unexpected repeat close: %v; calls %d", err, delegate.closes)
	}
	return goleanPoolReceipt{f, n, opError, closeError, delegate.closes == 1, retained, remaining}
}

func observeGoleanPoolWrite(t *testing.T, f goleanPoolFixture) goleanPoolReceipt {
	t.Helper()
	var w pooledFlateWriter
	sink := &goleanPoolSink{failed: f.CloseError != 0}
	if f.Live != 0 {
		wrapper := newFlateWriter(sink).(*pooledFlateWriter)
		w.fw = wrapper.fw
	}
	n, err := w.Write(f.Data)
	opError := goleanPoolError(t, err, "Write after Close")
	retained := w.fw != nil
	closeError := goleanPoolError(t, w.Close(), "")
	remaining := w.fw != nil
	calls := sink.calls
	if err := w.Close(); err != nil || sink.calls != calls {
		t.Fatalf("unexpected repeat close: %v; calls %d", err, sink.calls)
	}
	return goleanPoolReceipt{f, n, opError, closeError, calls > 0, retained, remaining}
}

func TestGoLeanFlatePoolMethods(t *testing.T) {
	fixtures, err := os.Open(os.Getenv("GOLEAN_ZIP_FLATE_POOL_IN"))
	if err != nil {
		t.Fatal(err)
	}
	defer fixtures.Close()
	results, err := os.Create(os.Getenv("GOLEAN_ZIP_FLATE_POOL_OUT"))
	if err != nil {
		t.Fatal(err)
	}
	defer results.Close()
	decoder := gob.NewDecoder(fixtures)
	encoder := gob.NewEncoder(results)
	for {
		var f goleanPoolFixture
		if err := decoder.Decode(&f); err == io.EOF {
			return
		} else if err != nil {
			t.Fatal(err)
		}
		observe := observeGoleanPoolRead
		if f.Writer != 0 {
			observe = observeGoleanPoolWrite
		}
		if err := encoder.Encode(observe(t, f)); err != nil {
			t.Fatal(err)
		}
	}
}
