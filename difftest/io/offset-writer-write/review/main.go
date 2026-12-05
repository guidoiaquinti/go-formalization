package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"log"
	"math"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type writerAtFunc func([]byte, int64) (int, error)

func (f writerAtFunc) WriteAt(p []byte, at int64) (int, error) { return f(p, at) }

func main() {
	sentinel := errors.New("review write failure")
	calls := 0
	writer := writerAtFunc(func(p []byte, at int64) (int, error) {
		calls++
		switch calls {
		case 1:
			if at != math.MaxInt64 || !bytes.Equal(p, []byte{0xff, 0x00}) {
				log.Fatalf("first delegation at %d with %x", at, p)
			}
			return 1, sentinel
		case 2:
			if at != math.MinInt64 || len(p) != 0 {
				log.Fatalf("second delegation at %d with %x", at, p)
			}
			return 0, nil
		default:
			log.Fatal("unexpected delegated write")
			return 0, nil
		}
	})
	offset := io.NewOffsetWriter(writer, math.MaxInt64)
	if n, err := offset.Write([]byte{0xff, 0x00}); n != 1 || err != sentinel {
		log.Fatalf("first write = (%d, %v)", n, err)
	}
	if n, err := offset.Write(nil); n != 0 || err != nil || calls != 2 {
		log.Fatalf("zero-byte write = (%d, %v), calls = %d", n, err, calls)
	}
	const row = "9223372036854775807 -1 1 3\n"
	const want = "none 0 2 9223372036854775807 | 9223372036854775807 1 3 -9223372036854775808"
	if got := check.LeanRows("godiff-io-offset-writer-write", 1, strings.NewReader(row))[0]; got != want {
		log.Fatalf("wrapped write control: got %q, want %q", got, want)
	}
	fmt.Println("Go and Lean passed advancing on error at the signed boundary")
}
