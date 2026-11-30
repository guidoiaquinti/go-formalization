package strconv_test

import (
	"encoding/gob"
	"fmt"
	inner "internal/strconv"
	"io"
	"os"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
)

type goLeanFormatHelperFixture struct {
	Word                                             uint64
	Base                                             int
	Negative, Append                                 bool
	Length, Width, DigitWidth, Scale, Small, E2, E10 int
	Nil                                              bool
	Backing                                          []byte
	Want                                             string
}

func goLeanFormatWire(in []byte) string {
	fields := make([]string, len(in))
	for i, v := range in {
		fields[i] = strconv.Itoa(int(v))
	}
	return strings.Join(fields, ",")
}

func goLeanFormatOptional(in []byte) string {
	if in == nil {
		return "nil"
	}
	return "x" + goLeanFormatWire(in)
}

func goLeanFormatCatch(reason string, call func() string, failed string) (out string) {
	defer func() {
		if p := recover(); p != nil {
			if reason == "bounds" {
				err, ok := p.(runtime.Error)
				if !ok || !strings.Contains(err.Error(), "slice bounds out of range") {
					panic(p)
				}
			} else if p != reason {
				panic(p)
			}
			out = failed
		}
	}()
	return call()
}

func TestGoLeanFormatHelpers(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_STRCONV_FORMAT_HELPERS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	decoder := gob.NewDecoder(f)
	for i := 0; ; i++ {
		var r goLeanFormatHelperFixture
		if err := decoder.Decode(&r); err != nil {
			if err != io.EOF || i == 0 {
				t.Fatalf("row %d: %v", i, err)
			}
			break
		}
		if !r.Nil && r.Backing == nil {
			r.Backing = []byte{}
		}
		decimal := make([]byte, r.Width)
		inner.GoLeanFormatBase10(decimal, r.Word)
		s := goLeanFormatCatch("bounds", func() string { return goLeanFormatOptional([]byte(inner.GoLeanSmall(r.Small))) }, "nil")
		tail := slices.Clone(r.Backing[:r.Length])
		gotTail := goLeanFormatCatch("bounds", func() string {
			off := inner.RuntimeFormatBase10(tail, r.Word)
			return fmt.Sprintf("%d:%s", off, goLeanFormatWire(tail))
		}, "panic")
		out := slices.Clone(r.Backing[:r.Length])
		dp, nd := inner.GoLeanSetDigits(out, r.Word, r.Scale, r.DigitWidth)
		original := slices.Clone(r.Backing)
		radix := goLeanFormatCatch("strconv: illegal AppendInt/FormatInt base", func() string {
			dst, text := inner.GoLeanFormatBits(original[:r.Length:len(original)], r.Word, r.Base, r.Negative, r.Append)
			reused := len(dst) > 0 && len(original) > 0 && &dst[0] == &original[0]
			return fmt.Sprintf("%s:%s:%s:%t", goLeanFormatOptional(dst), goLeanFormatWire([]byte(text)),
				goLeanFormatOptional(original), reused)
		}, "panic")
		got := fmt.Sprintf("%d|%d|%d|%s|%s|%s|%d:%d:%s|%s", inner.GoLeanNumDigits(r.Word), inner.GoLeanLog10Pow2(r.E2),
			inner.GoLeanLog2Pow10(r.E10), s, goLeanFormatWire(decimal), gotTail, dp, nd, goLeanFormatWire(out), radix)
		if got != r.Want {
			t.Fatalf("row %d %+v: Go %q", i, r, got)
		}
	}
}
