package zip

import (
	"bytes"
	"compress/flate"
	"errors"
	"io"
	"testing"
)

type reviewFailedFlateSink struct{ cause error }

func (s reviewFailedFlateSink) Write([]byte) (int, error) { return 0, s.cause }

func TestGoLeanFlatePoolWriterReview(t *testing.T) {
	var compressed bytes.Buffer
	fw, err := flate.NewWriter(&compressed, flate.NoCompression)
	if err != nil {
		t.Fatal(err)
	}
	w := &pooledFlateWriter{fw: fw}
	payload := []byte{0, 0xff, 0x80, 0x5a}
	n, err := w.Write(payload)
	if n != len(payload) || err != nil || w.fw != fw {
		t.Fatalf("Write = (%d, %v), handle retained %t", n, err, w.fw == fw)
	}
	if err := w.Close(); err != nil || w.fw != nil {
		t.Fatalf("Close = %v, handle cleared %t", err, w.fw == nil)
	}
	reader := flate.NewReader(bytes.NewReader(compressed.Bytes()))
	defer reader.Close()
	data, err := io.ReadAll(reader)
	if err != nil || !bytes.Equal(data, payload) {
		t.Fatalf("decoded (%x, %v), want %x", data, err, payload)
	}

	sentinel := errors.New("review sticky flate failure")
	fw, err = flate.NewWriter(reviewFailedFlateSink{cause: sentinel}, flate.NoCompression)
	if err != nil {
		t.Fatal(err)
	}
	if err := fw.Flush(); err != sentinel {
		t.Fatalf("poisoning flush = %v, want sentinel", err)
	}
	w = &pooledFlateWriter{fw: fw}
	if n, err := w.Write(payload); n != 0 || err != sentinel || w.fw != fw {
		t.Fatalf("failed Write = (%d, %v), handle retained %t", n, err, w.fw == fw)
	}
	if err := w.Close(); err != sentinel || w.fw != nil {
		t.Fatalf("failed Close = %v, handle cleared %t", err, w.fw == nil)
	}
	if err := w.Close(); err != nil {
		t.Fatalf("repeat Close = %v, want nil", err)
	}
}
