package zip

import (
	"bytes"
	"encoding/binary"
	"io"
	"testing"
)

type independentCopySink struct {
	bytes.Buffer
	headerLength int
}

func (w *independentCopySink) Write(p []byte) (int, error) {
	if w.Len() == w.headerLength && len(p) > 1 {
		return w.Buffer.Write(p[:1])
	}
	return w.Buffer.Write(p)
}

func TestGoLeanWriterCopyIndependent(t *testing.T) {
	t.Run("literalReceipts", TestGoLeanWriterCopy)
	t.Run("openFailurePrecedesPreparation", func(t *testing.T) {
		source := &goleanCopyReader{data: make([]byte, fileHeaderLen)}
		file := &File{zipr: source}
		prior := &fileWriter{header: &header{}, comp: goleanCopyPrior{}}
		var dst bytes.Buffer
		w := Writer{cw: &countWriter{w: &dst}, last: prior}
		if err := w.Copy(file); err != ErrFormat {
			t.Fatalf("got %v, want exact ErrFormat", err)
		}
		if prior.closed || w.last != prior || source.bodyReads != 0 || dst.Len() != 0 || len(w.dir) != 0 {
			t.Fatal("raw-open failure changed destination preparation state")
		}
	})
	t.Run("partialWriteRemainsVisible", func(t *testing.T) {
		const name = "payload"
		raw := append(make([]byte, fileHeaderLen), 0x80, 0xff, 0x00)
		binary.LittleEndian.PutUint32(raw, fileHeaderSignature)
		source := &goleanCopyReader{data: raw}
		file := &File{FileHeader: FileHeader{Name: name, Method: 99, CompressedSize64: 3}, zipr: source}
		dst := &independentCopySink{headerLength: fileHeaderLen + len(name)}
		w := Writer{cw: &countWriter{w: dst}}
		if err := w.Copy(file); err != io.ErrShortWrite {
			t.Fatalf("got %v, want exact ErrShortWrite", err)
		}
		if len(w.dir) != 1 || source.bodyReads != 1 || !bytes.Equal(dst.Bytes()[dst.headerLength:], []byte{0x80}) {
			t.Fatal("short copy did not retain the header and accepted prefix")
		}
	})
}
