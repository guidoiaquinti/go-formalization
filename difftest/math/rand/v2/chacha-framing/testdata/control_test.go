package rand

import (
	"bytes"
	"runtime"
	"strings"
	"testing"
)

func TestGoLeanChaChaFramingControl(t *testing.T) {
	cutIsView := func(cut func([]byte, []byte) ([]byte, bool)) bool {
		storage := []byte{1, 66, 67, 68}
		input := storage[:3]
		suffix, ok := cut(input, []byte{1})
		if !ok || cap(suffix) != 3 || !bytes.Equal(suffix, []byte{66, 67}) {
			return false
		}
		suffix[0] = 99
		mismatch, found := cut(input, []byte{1, 67})
		return !found && cap(mismatch) == 4 && &mismatch[0] == &input[0] && input[1] == 99
	}
	copyOnMatch := func(input, prefix []byte) ([]byte, bool) {
		suffix, found := cutPrefix(input, prefix)
		if !found {
			return suffix, false
		}
		cloned := make([]byte, len(suffix), cap(suffix))
		copy(cloned, suffix)
		return cloned, true
	}
	if !cutIsView(cutPrefix) || cutIsView(copyOnMatch) {
		t.Fatal("prefix fixture failed to distinguish a retained backing view from a copy")
	}
	hasWrapPanic := func(read func([]byte) ([]byte, []byte, bool)) (panicked bool) {
		defer func() {
			if failure := recover(); failure != nil {
				err, ok := failure.(runtime.Error)
				panicked = ok && strings.Contains(err.Error(), "slice bounds out of range")
			}
		}()
		read([]byte{255})
		return false
	}
	widenBeforeAdd := func(input []byte) ([]byte, []byte, bool) {
		end := 1 + int(input[0])
		if len(input) < end {
			return nil, nil, false
		}
		return input[1:end], input[end:], true
	}
	if !hasWrapPanic(readUint8LengthPrefixed) || hasWrapPanic(widenBeforeAdd) {
		t.Fatal("length fixture failed to distinguish narrow addition from widened addition")
	}
	buf, rest, ok := readUint8LengthPrefixed(make([]byte, 1, 3))
	if !ok || buf == nil || rest == nil || cap(buf) != 2 || cap(rest) != 2 {
		t.Fatal("zero-length record changed the empty backing views")
	}
}
