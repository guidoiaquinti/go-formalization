package runtime_test

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

func realBoundsPanic(code int, x int64, y int) (text string) {
	defer func() {
		e := recover().(runtime.Error)
		e.RuntimeError()
		text = e.Error()
	}()
	s := make([]byte, y)
	switch code {
	case 0:
		_ = s[x]
	case 1:
		_ = string(s)[:x]
	case 2:
		_ = s[:x]
	case 3:
		_ = s[x:y]
	case 5:
		_ = s[:0:x]
	case 6:
		_ = s[:x:y]
	case 7:
		_ = s[x:y:y]
	case 8:
		_ = (*[3]byte)(s)
	}
	return
}

func TestGoLeanBoundsFormat(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_RUNTIME_BOUNDS_VECTORS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	decoder := json.NewDecoder(f)
	integer := func(text string) int64 {
		n, err := strconv.ParseInt(text, 10, 64)
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
	for {
		var fixture [2]string
		err := decoder.Decode(&fixture)
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		fields := strings.Split(fixture[0], "|")
		var got string
		switch fields[0] {
		case "d":
			got = string(runtime.GoLeanAppendIntStr([]byte(fields[1]), integer(fields[2]), fields[3] == "true"))
		case "b":
			got = runtime.GoLeanBoundsFormat(uint8(integer(fields[1])), integer(fields[2]), int(integer(fields[3])), fields[4] == "true") + "|returned"
		case "p":
			got = realBoundsPanic(int(integer(fields[1])), integer(fields[2]), int(integer(fields[3]))) + "|returned"
		case "a":
			addr, err := strconv.ParseUint(fields[2], 10, 64)
			if err != nil {
				t.Fatal(err)
			}
			n, text := runtime.GoLeanAddressFormat(fields[1], uintptr(addr))
			got = fmt.Sprintf("%d|%s|returned", n, text)
		case "m":
			runtime.GoLeanPlainMarker(fields[1])
			got = "returned"
		default:
			t.Fatalf("unknown fixture: %q", fixture[0])
		}
		if got != fixture[1] {
			t.Fatalf("%s: Go = %q, want %q", fixture[0], got, fixture[1])
		}
	}
}
