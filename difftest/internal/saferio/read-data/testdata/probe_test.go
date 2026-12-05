package saferio

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"testing"
)

var goLeanReaderError = errors.New("scripted reader failure")

type goLeanReadStep struct {
	count int
	err   error
}

type goLeanReader struct {
	steps []goLeanReadStep
	calls []string
}

func (r *goLeanReader) Read(p []byte) (int, error) {
	return r.ReadAt(p, 0)
}

func (r *goLeanReader) ReadAt(p []byte, off int64) (int, error) {
	r.calls = append(r.calls, fmt.Sprint(len(p), " ", off))
	if len(r.steps) == 0 {
		return 0, io.EOF
	}
	step := r.steps[0]
	r.steps = r.steps[1:]
	n := min(len(p), step.count)
	for i := range p[:n] {
		p[i] = byte((len(r.calls)-1)%251 + 1)
	}
	return n, step.err
}

func TestGoLeanReadData(t *testing.T) {
	statuses := []error{nil, io.EOF, io.ErrUnexpectedEOF, goLeanReaderError}
	file, err := os.Open(os.Getenv("GOLEAN_SAFERIO_READ_DATA_INPUT"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	for row := 0; scanner.Scan(); row++ {
		input, want, _ := strings.Cut(scanner.Text(), " | ")
		fields := strings.NewReader(input)
		var mode, steps int
		var count uint64
		var offset int64
		if _, err := fmt.Fscan(fields, &mode, &count, &offset, &steps); err != nil {
			t.Fatal(err)
		}
		reader := goLeanReader{steps: make([]goLeanReadStep, steps)}
		for i := range reader.steps {
			var status int
			if _, err := fmt.Fscan(fields, &reader.steps[i].count, &status); err != nil {
				t.Fatal(err)
			}
			reader.steps[i].err = statuses[status]
		}
		initial := append([]goLeanReadStep(nil), reader.steps...)
		var data []byte
		if mode == 1 {
			data, err = ReadDataAt(&reader, count, offset)
		} else {
			data, err = ReadData(&reader, count)
		}
		code := -1
		for i, status := range statuses {
			if err == status {
				code = i
				break
			}
		}
		got := strings.TrimSpace(fmt.Sprintf("%d %d %s", code, len(data), strings.Join(reader.calls, " ")))
		if got != want || (err != nil) != (data == nil) {
			t.Fatalf("row %d, input %q: got %q with nil data=%t, want %q", row, input, got, data == nil, want)
		}
		if err == nil {
			position := 0
			for i, step := range initial {
				if position == len(data) {
					break
				}
				n := min(step.count, len(data)-position)
				for _, b := range data[position : position+n] {
					if b != byte(i%251+1) {
						t.Fatalf("row %d: read data corrupted in response %d", row, i)
					}
				}
				position += n
			}
			if position != len(data) {
				t.Fatalf("row %d: checked %d of %d returned bytes", row, position, len(data))
			}
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
}
