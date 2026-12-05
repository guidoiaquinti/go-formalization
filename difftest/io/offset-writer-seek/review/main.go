package main

import (
	"fmt"
	"io"
	"log"
	"math"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type recorder struct {
	at int64
}

func (r *recorder) WriteAt(p []byte, at int64) (int, error) {
	r.at = at
	return len(p), nil
}

func main() {
	var input strings.Builder
	var want []string
	for _, fixture := range []struct {
		delta  int64
		whence int
		kind   string
		result int64
		next   int64
	}{
		{3, io.SeekStart, "ok", 3, 10},
		{-2, io.SeekCurrent, "ok", 3, 10},
		{-6, io.SeekCurrent, "offset", 0, 12},
		{-1, io.SeekStart, "offset", 0, 12},
		{0, 35, "whence", 0, 12},
	} {
		sink := new(recorder)
		w := io.NewOffsetWriter(sink, 7)
		if _, err := w.Write(make([]byte, 5)); err != nil {
			log.Fatal(err)
		}
		result, err := w.Seek(fixture.delta, fixture.whence)
		actualKind := "ok"
		if err != nil {
			actualKind = err.Error()
		}
		expectedError := map[string]string{"ok": "ok", "offset": "Seek: invalid offset", "whence": "Seek: invalid whence"}[fixture.kind]
		if _, err := w.Write(nil); err != nil || sink.at != fixture.next || result != fixture.result || actualKind != expectedError {
			log.Fatalf("seek (%d, %d) = (%d, %q), cursor %d", fixture.delta, fixture.whence, result, actualKind, sink.at)
		}
		fmt.Fprintf(&input, "7 12 %d %d\n", fixture.delta, fixture.whence)
		want = append(want, fmt.Sprintf("%s %d %d", fixture.kind, fixture.result, fixture.next))
	}
	sink := new(recorder)
	w := io.NewOffsetWriter(sink, math.MaxInt64)
	result, seekErr := w.Seek(1, io.SeekStart)
	if _, err := w.Write(nil); err != nil || seekErr == nil || seekErr.Error() != "Seek: invalid offset" ||
		result != 0 || sink.at != math.MaxInt64 {
		log.Fatalf("wrapping SeekStart = (%d, %v), cursor %d", result, seekErr, sink.at)
	}
	fmt.Fprintf(&input, "%d %d 1 0\n", int64(math.MaxInt64), int64(math.MaxInt64))
	want = append(want, fmt.Sprintf("offset 0 %d", int64(math.MaxInt64)))
	for i, got := range check.LeanRows("godiff-io-offset-writer-seek", len(want), strings.NewReader(input.String())) {
		if got != want[i] {
			log.Fatalf("seek control %d: got %q, want %q", i+1, got, want[i])
		}
	}
	fmt.Println("Six seek reviewer controls passed")
}
