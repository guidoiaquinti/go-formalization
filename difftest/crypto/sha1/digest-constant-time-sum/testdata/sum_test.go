package sha1

import (
	"bufio"
	"bytes"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanSHA1DigestConstantTimeSum(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_SHA1_DIGEST_CONSTANT_TIME_SUM"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	messages := map[int]string{
		0: "", 3: "abc",
		55: strings.Repeat("a", 55),
		56: strings.Repeat("a", 56),
		62: "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789",
		80: strings.Repeat("1234567890", 8),
	}
	scanner := bufio.NewScanner(f)
	rows := 0
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) < Size+1 {
			t.Fatalf("row %d: short fixture", rows)
		}
		length, err := strconv.Atoi(fields[0])
		message, known := messages[length]
		if err != nil || !known {
			t.Fatalf("row %d: invalid message length %q", rows, fields[0])
		}
		octets := make([]byte, len(fields)-1)
		for i, field := range fields[1:] {
			b, err := strconv.ParseUint(field, 10, 8)
			if err != nil {
				t.Fatalf("row %d: %v", rows, err)
			}
			octets[i] = byte(b)
		}
		checksum, prefix := octets[:Size], octets[Size:]
		want := append(bytes.Clone(prefix), checksum...)
		state := digest{}
		state.Reset()
		if _, err := state.Write([]byte(message)); err != nil {
			t.Fatal(err)
		}
		before := state
		for _, spare := range []int{0, Size - 1, Size} {
			buffer := make([]byte, len(prefix), len(prefix)+spare)
			copy(buffer, prefix)
			got := state.ConstantTimeSum(buffer)
			if !bytes.Equal(got, want) || !bytes.Equal(buffer, prefix) || state != before {
				t.Fatalf("row %d, spare %d: got %x, want %x, state preserved %t", rows, spare, got, want, state == before)
			}
			if spare == Size && &got[0] != &buffer[:cap(buffer)][0] {
				t.Fatalf("row %d: append did not reuse sufficient capacity", rows)
			}
		}
		if len(prefix) == 0 && !bytes.Equal(state.ConstantTimeSum(nil), want) {
			t.Fatalf("row %d: nil prefix", rows)
		}
		rows++
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
	if rows != 51000 {
		t.Fatalf("got %d rows, want 51000", rows)
	}
	t.Logf("%d digest.ConstantTimeSum profiles passed", rows)
}
