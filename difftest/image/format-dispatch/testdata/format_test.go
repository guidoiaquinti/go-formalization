package image

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"image/color"
	"io"
	"os"
	"strconv"
	"strings"
	"testing"
)

type goLeanPeek struct {
	*bytes.Reader
	source  []byte
	failure int
	trace   []string
}

func (r *goLeanPeek) Peek(n int) ([]byte, error) {
	r.trace = append(r.trace, strconv.Itoa(n))
	remaining := r.source[len(r.source)-r.Len():]
	if n == r.failure || n > len(remaining) {
		return remaining, io.EOF
	}
	return remaining[:n], nil
}

func TestGoLeanFormatDispatch(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_IMAGE_DISPATCH_INPUT"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	callbackError := errors.New("synthetic decoder callback")
	initial, _ := atomicFormats.Load().([]format)
	defer atomicFormats.Store(initial)

	for line := 1; scanner.Scan(); line++ {
		input, want, ok := strings.Cut(scanner.Text(), "\t")
		if !ok {
			t.Fatalf("profile %d: no expected result", line)
		}
		asInts := strings.Fields(input)
		values := make([]int, len(asInts))
		for i, raw := range asInts {
			values[i], err = strconv.Atoi(raw)
			if err != nil {
				t.Fatal(err)
			}
		}
		peek, failure, count, magicLen, testSize := values[0] == 1, values[1], values[2], values[3], values[4]
		values = values[5:]
		readBytes := func(n int) []byte {
			data := make([]byte, n)
			for i := range data {
				data[i] = byte(values[i])
			}
			values = values[n:]
			return data
		}
		var expectedReader io.Reader
		var consumed []byte
		callbackCalls := 0
		read := func(r io.Reader) {
			if expectedReader != nil && r != expectedReader {
				t.Fatal("registered callback received a different peek reader")
			}
			consumed, err = io.ReadAll(r)
			if err != nil {
				t.Fatal(err)
			}
			callbackCalls++
		}

		atomicFormats.Store([]format(nil))
		for i := range count {
			name, dec, cfg, fails, n := values[0], values[1] == 1, values[2] == 1, values[3] == 1, values[4]
			values = values[5:]
			magic := string(readBytes(n))
			var decode func(io.Reader) (Image, error)
			var config func(io.Reader) (Config, error)
			var failure error
			if fails {
				failure = callbackError
			}
			if dec {
				decode = func(r io.Reader) (Image, error) {
					read(r)
					return NewGray(Rect(0, 0, name, 1)), failure
				}
			}
			if cfg {
				config = func(r io.Reader) (Config, error) {
					read(r)
					return Config{ColorModel: color.GrayModel, Width: name, Height: 1}, failure
				}
			}
			RegisterFormat(strconv.Itoa(name), magic, decode, config)
			registered, _ := atomicFormats.Load().([]format)
			if len(registered) != i+1 {
				t.Fatalf("profile %d: registered length %d, want %d", line, len(registered), i+1)
			}
			last := registered[i]
			if last.name != strconv.Itoa(name) || last.magic != magic ||
				(last.decode != nil) != dec || (last.decodeConfig != nil) != cfg {
				t.Fatalf("profile %d: incorrect registered fields: %v", line, registered)
			}
		}
		registered, _ := atomicFormats.Load().([]format)
		names := make([]string, len(registered))
		for i, f := range registered {
			names[i] = f.name
		}
		magic := string(readBytes(magicLen))
		payload := readBytes(len(values))
		newReader := func() io.Reader {
			base := bytes.NewReader(payload)
			if peek {
				return &goLeanPeek{Reader: base, source: payload, failure: failure}
			}
			return base
		}

		source := newReader()
		wrapped := asReader(source)
		reused := wrapped == source
		if !reused {
			if _, ok := wrapped.(*bufio.Reader); !ok {
				t.Fatalf("profile %d: expected bufio.Reader, got %T", line, wrapped)
			}
		}
		if got, err := io.ReadAll(wrapped); err != nil || !bytes.Equal(got, payload) {
			t.Fatalf("profile %d: wrapping changed the payload", line)
		}

		probe := &goLeanPeek{Reader: bytes.NewReader(payload), source: payload, failure: failure}
		if !peek {
			probe.failure = -1
		}
		selected := sniff(probe).name
		if selected == "" {
			selected = "0"
		}
		if probe.Len() != len(payload) {
			t.Fatalf("profile %d: sniff consumed input", line)
		}

		result := func(name string, failure error, resultName int) string {
			if failure == ErrFormat {
				if name != "" || resultName != 0 || callbackCalls != 0 {
					t.Fatalf("profile %d changed an unknown-format return", line)
				}
				return "0:0:"
			}
			if name != strconv.Itoa(resultName) || callbackCalls != 1 {
				t.Fatalf("profile %d changed callback result, identity or call count", line)
			}
			status := 1
			if failure == callbackError {
				status = 2
			} else if failure != nil {
				t.Fatalf("profile %d: unexpected callback error %s", line, failure)
			}
			out := make([]string, len(consumed))
			for i, value := range consumed {
				out[i] = strconv.Itoa(int(value))
			}
			return fmt.Sprintf("%s:%d:%s", name, status, strings.Join(out, ","))
		}

		source = newReader()
		if peek {
			expectedReader = source
		}
		decoded, name, err := Decode(source)
		var resultName int
		if decoded != nil {
			resultName = decoded.Bounds().Dx()
		}
		decodeResult := result(name, err, resultName)

		source = newReader()
		if peek {
			expectedReader = source
		}
		callbackCalls = 0
		c, name, err := DecodeConfig(source)
		if (c.Width != 0 && (c.Height != 1 || c.ColorModel != color.GrayModel)) ||
			(c.Width == 0 && (c.Height != 0 || c.ColorModel != nil)) {
			t.Fatalf("profile %d: incorrect config result %+v", line, c)
		}
		configResult := result(name, err, c.Width)
		got := fmt.Sprintf("%s | %t | %t | %s:%s | %s | %s", strings.Join(names, ","), reused,
			match(magic, payload[:testSize]), strings.Join(probe.trace, ","), selected, decodeResult, configResult)
		if got != want {
			t.Fatalf("profile %d %s: Go=%q, want %q", line, input, got, want)
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
}
