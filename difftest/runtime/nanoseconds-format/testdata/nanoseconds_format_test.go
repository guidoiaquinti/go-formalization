package runtime_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"runtime"
	"testing"
)

func TestGoLeanFmtNSAsMS(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_RUNTIME_NANOSECONDS_FORMAT"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	decode := json.NewDecoder(f)
	for {
		var fixture struct {
			NS           uint64
			Size, Offset int
			Rendered     string
		}
		err := decode.Decode(&fixture)
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		backing := bytes.Repeat([]byte{'#'}, fixture.Size+2)
		buf := backing[1 : 1+fixture.Size]
		output := runtime.GoLeanFmtNSAsMS(buf, fixture.NS)
		want := fmt.Sprintf("%d:%s", fixture.Offset, fixture.Rendered)
		if len(output) != len(fixture.Rendered) || string(output) != fixture.Rendered || &output[0] != &buf[fixture.Offset] {
			t.Fatalf("ns %d buffer %d: rendered %q or wrong offset, want %s", fixture.NS, fixture.Size, output, want)
		}
		end := 1 + fixture.Offset + len(fixture.Rendered)
		for index, value := range backing {
			if (index < 1+fixture.Offset || index >= end) && value != '#' {
				t.Fatalf("ns %d modified unwritten backing byte %d", fixture.NS, index)
			}
		}
	}
}
