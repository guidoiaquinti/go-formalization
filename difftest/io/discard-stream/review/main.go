package main

import (
	"fmt"
	"io"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	w := io.Discard.(io.StringWriter)
	for _, fixture := range []struct {
		payload string
		length  int
	}{
		{"\x00\xffé", 4},
		{"", 0},
	} {
		if n, err := w.WriteString(fixture.payload); n != fixture.length || err != nil {
			log.Fatalf("discard.WriteString(%q) = (%d, %v)", fixture.payload, n, err)
		}
	}
	want := []string{"4 true", "0 true"}
	for i, got := range check.LeanRows("godiff-io-discard-stream", len(want), strings.NewReader("0 0 255 195 169\n0\n")) {
		if got != want[i] {
			log.Fatalf("discard.WriteString control %d: got %q, want %q", i+1, got, want[i])
		}
	}
	fmt.Println("Two discard.WriteString controls passed")
}
