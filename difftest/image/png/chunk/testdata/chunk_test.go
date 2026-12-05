package png

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"hash/crc32"
	"io"
	"os"
	"strconv"
	"strings"
	"testing"
)

var errPNGSink = errors.New("PNG test sink failure")

type pngSink struct {
	output         bytes.Buffer
	calls, failure int
}

func (s *pngSink) Write(data []byte) (int, error) {
	s.calls++
	if s.calls == s.failure {
		return 0, errPNGSink
	}
	return s.output.Write(data)
}

func TestGoLeanPNGChunk(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_PNG_CHUNK_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	var cases []struct {
		Failure, Prefailed, Length, SignatureSize, CorruptSignature, ChecksumSize, CorruptChecksum int
		Payload                                                                                    []byte
		Want                                                                                       string
	}
	if err := json.NewDecoder(file).Decode(&cases); err != nil {
		t.Fatal(err)
	}
	render := func(data []byte) string {
		parts := make([]string, len(data))
		for j, b := range data {
			parts[j] = strconv.Itoa(int(b))
		}
		return strings.Join(parts, ",")
	}
	status := func(err error) string {
		switch err {
		case nil:
			return "ok"
		case io.EOF:
			return "EOF"
		case io.ErrUnexpectedEOF:
			return "short"
		case FormatError("bad IEND length"):
			return "length"
		case FormatError("invalid checksum"):
			return "checksum"
		case FormatError("not a PNG file"):
			return "signature"
		default:
			return err.Error()
		}
	}
	for i, tc := range cases {
		makeEncoder := func() (*encoder, *pngSink) {
			s := &pngSink{failure: tc.Failure}
			e := &encoder{w: s}
			if tc.Prefailed == 1 {
				e.err = errPNGSink
			}
			return e, s
		}
		writeResult := func(e *encoder, s *pngSink) string {
			if e.err != nil && e.err != errPNGSink {
				t.Fatalf("case %d: unexpected sink error %v", i, e.err)
			}
			return fmt.Sprintf("%t:%d:%s", e.err != nil, s.calls, render(s.output.Bytes()))
		}
		e, s := makeEncoder()
		e.writeChunk(tc.Payload, "tEXt")
		chunk := writeResult(e, s)
		e, s = makeEncoder()
		e.writeIEND()
		end := writeResult(e, s)
		e, s = makeEncoder()
		n, err := e.Write(tc.Payload)
		if err != e.err {
			t.Fatalf("case %d: return error differs from state", i)
		}
		idat := fmt.Sprintf("%d:%s", n, writeResult(e, s))

		signature := append([]byte(pngHeader), 13)
		if tc.CorruptSignature == 1 {
			signature[0] = 0
		}
		r := bytes.NewReader(signature[:tc.SignatureSize])
		d := decoder{r: r}
		err = d.checkHeader()
		header := fmt.Sprintf("%s:%d", status(err), tc.SignatureSize-r.Len())
		crc := crc32.ChecksumIEEE([]byte("IEND"))
		if tc.CorruptChecksum == 1 {
			crc ^= 1
		}
		checksum := append(binary.BigEndian.AppendUint32(nil, crc), 13)[:tc.ChecksumSize]
		d.crc = crc32.NewIEEE()
		d.crc.Write([]byte("IEND"))
		r.Reset(checksum)
		err = d.verifyChecksum()
		check := fmt.Sprintf("%s:%d", status(err), tc.ChecksumSize-r.Len())
		r.Reset(checksum)
		err = d.parseIEND(uint32(tc.Length))
		parsed := fmt.Sprintf("%s:%d", status(err), tc.ChecksumSize-r.Len())
		got := strings.Join([]string{chunk, end, idat, header, check, parsed,
			render([]byte(FormatError(tc.Payload).Error())), render([]byte(UnsupportedError(tc.Payload).Error()))}, "|")
		if got != tc.Want {
			t.Fatalf("case %d: got %q; want %q", i, got, tc.Want)
		}
	}
}
