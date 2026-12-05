package runtime_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	rand1 "math/rand"
	rand2 "math/rand/v2"
	"os"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

type formatSource interface{ String() string }
type formatTarget interface{ Do() }

func recoverAssertion(run func()) (got *runtime.TypeAssertionError) {
	defer func() { got = recover().(*runtime.TypeAssertionError) }()
	run()
	return
}

func scopedValue() any {
	type formatToken int
	return formatToken(1)
}

func realAssertion(id string) string {
	switch id {
	case "nil":
		return recoverAssertion(func() { var x any; _ = x.(int) }).Error()
	case "named":
		return recoverAssertion(func() { var x formatSource; _ = x.(formatTarget) }).Error()
	case "mismatch":
		return recoverAssertion(func() { var x any = 1; _ = x.(string) }).Error()
	case "missing":
		return recoverAssertion(func() { var x any = "test"; _ = x.(formatTarget) }).Error()
	case "scopes":
		type formatToken int
		return recoverAssertion(func() { _ = scopedValue().(formatToken) }).Error()
	case "packages":
		return recoverAssertion(func() { var x any = rand1.Rand{}; _ = x.(rand2.Rand) }).Error()
	default:
		panic("unknown assertion case")
	}
}

func TestGoLeanErrorFormat(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_RUNTIME_FORMAT_VECTORS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	decoder := json.NewDecoder(f)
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
		case "a":
			got = realAssertion(fields[1])
		case "e":
			got = runtime.GoLeanRuntimeErrorString(fields[1])
		case "p":
			got = runtime.GoLeanRuntimePlainError(fields[1])
		case "i":
			size, err := strconv.Atoi(fields[1])
			if err != nil {
				t.Fatal(err)
			}
			value, err := strconv.ParseUint(fields[2], 10, 64)
			if err != nil {
				t.Fatal(err)
			}
			buf := bytes.Repeat([]byte{'#'}, size)
			suffix := runtime.GoLeanRuntimeItoa(buf, value)
			offset := size - len(suffix)
			if &suffix[0] != &buf[offset] || string(buf[:offset]) != strings.Repeat("#", offset) {
				t.Fatalf("itoa(%d, %d) did not preserve the prefix and alias the correct suffix", size, value)
			}
			got = fmt.Sprintf("%d:%s", offset, suffix)
		default:
			t.Fatalf("unknown fixture: %q", fixture[0])
		}
		if got != fixture[1] {
			t.Fatalf("%s: Go = %q, want %q", fixture[0], got, fixture[1])
		}
	}
}
