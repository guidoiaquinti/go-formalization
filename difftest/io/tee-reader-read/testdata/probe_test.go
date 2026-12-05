package io_test

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"testing"
)

type goLeanTeeReadFunc func([]byte) (int, error)
type goLeanTeeWriteFunc func([]byte) (int, error)

func (f goLeanTeeReadFunc) Read(p []byte) (int, error)   { return f(p) }
func (f goLeanTeeWriteFunc) Write(p []byte) (int, error) { return f(p) }

func TestGoLeanTeeRead(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_TEE_READ_INPUT"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	input := bufio.NewReader(file)
	failures := []error{nil, io.EOF, errors.New("fixture read"), errors.New("fixture write")}
	profiles := 0
	for {
		var n, rerr, written, werr, start, wantN, wantTag int
		_, err := fmt.Fscan(input, &n, &rerr, &written, &werr, &start, &wantN, &wantTag)
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		profiles++
		payload := make([]byte, n)
		for i := range payload {
			payload[i] = byte(start + 17*i)
		}
		buffer := bytes.Repeat([]byte{0xa5}, n+4)
		reads, writes := 0, 0
		reader := goLeanTeeReadFunc(func(p []byte) (int, error) {
			reads++
			if writes != 0 || len(p) != n+2 {
				t.Fatalf("profile %d: unexpected read request length or callback order", profiles)
			}
			return copy(p, payload), failures[rerr]
		})
		writer := goLeanTeeWriteFunc(func(p []byte) (int, error) {
			writes++
			if reads != 1 || !bytes.Equal(p, payload) {
				t.Fatalf("profile %d: write saw %x after %d reads, want %x after one read", profiles, p, reads, payload)
			}
			return min(written, len(p)), failures[werr]
		})
		got, err := io.GoLeanTeeRead(reader, writer, buffer[1:len(buffer)-1])
		wantBuffer := bytes.Repeat([]byte{0xa5}, len(buffer))
		copy(wantBuffer[1:], payload)
		wantWrites := 0
		if n > 0 {
			wantWrites = 1
		}
		if reads != 1 || writes != wantWrites || got != wantN || err != failures[wantTag] || !bytes.Equal(buffer, wantBuffer) {
			t.Fatalf("profile %d: got count=%d err=%v read/write=%d/%d buffer=%x, want %d %v 1/%d %x",
				profiles, got, err, reads, writes, buffer, wantN, failures[wantTag], wantWrites, wantBuffer)
		}
	}
	if profiles != 50415 {
		t.Fatalf("read %d profiles, want 50415", profiles)
	}
}
