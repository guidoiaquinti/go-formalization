package comment

import (
	"bufio"
	"bytes"
	"os"
	"strconv"
	"strings"
	"testing"
)

func observeLayoutOperation(run func()) (panicked bool) {
	defer func() { panicked = recover() != nil }()
	run()
	return
}

func TestGoLeanLineLayout(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_DOC_COMMENT_LAYOUT_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	scan := bufio.NewScanner(file)
	for scan.Scan() {
		fields := strings.Fields(scan.Text())
		data := make([]byte, len(fields)-1)
		for i, field := range fields[1:] {
			b, err := strconv.ParseUint(field, 10, 8)
			if err != nil {
				t.Fatal(err)
			}
			data[i] = byte(b)
		}
		text := string(data)
		leading := len(data) - len(bytes.TrimLeft(data, " \t"))
		if got := indented(text); got != (leading > 0) {
			t.Fatalf("indented(%x) = %t, want %t", data, got, leading > 0)
		}
		if got := leadingSpace(text); got != text[:leading] {
			t.Fatalf("leadingSpace(%x) = %x, want %x", data, got, data[:leading])
		}
		var buffer *bytes.Buffer
		if fields[0] == "1" {
			buffer = bytes.NewBuffer(append([]byte{0xff}, data...))
			buffer.Next(1) // Exercise a live buffer whose visible window starts after its first backing byte.
		}
		if panicked := observeLayoutOperation(func() { writeNL(buffer) }); panicked != (buffer == nil) {
			t.Fatalf("writeNL(%x): unexpected panic state %t", data, panicked)
		}
		if buffer != nil {
			want := append(bytes.Clone(bytes.TrimRight(data, " \t")), '\n')
			if !bytes.Equal(buffer.Bytes(), want) {
				t.Fatalf("writeNL(%x) = %x, want %x", data, buffer.Bytes(), want)
			}
		}
		var penalty int64
		if panicked := observeLayoutOperation(func() { penalty = wrapPenalty(text) }); panicked != (len(data) == 0) {
			t.Fatalf("wrapPenalty(%x): unexpected panic state %t", data, panicked)
		}
		if len(data) > 0 {
			want := int64(64)
			if bytes.LastIndexAny(data, ".,:;") == len(data)-1 {
				want = 0
			}
			if penalty != want {
				t.Fatalf("wrapPenalty(%x) = %d, want %d", data, penalty, want)
			}
		}
	}
	if err := scan.Err(); err != nil {
		t.Fatal(err)
	}
}
