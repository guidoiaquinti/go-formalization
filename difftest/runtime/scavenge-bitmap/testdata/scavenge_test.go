package runtime_test

import (
	"bufio"
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

type scavengeFixture struct {
	Mode                      int
	Word, Search, Least, Hint uint64
	Allocated, Scavenged      [8]uint64
}

func TestGoLeanScavengeBitmap(t *testing.T) {
	pages, huge := runtime.GoLeanScavengeBitmapProfile()
	if strconv.IntSize != 64 || pages != 512 {
		t.Fatal("scavenge bitmap profile requires 512 pages and 64-bit words")
	}
	in, err := os.Open(os.Getenv("GOLEAN_SCAVENGE_INPUT"))
	if err != nil {
		t.Fatal(err)
	}
	defer in.Close()
	out, err := os.Create(os.Getenv("GOLEAN_SCAVENGE_OUTPUT"))
	if err != nil {
		t.Fatal(err)
	}
	defer out.Close()
	writer := bufio.NewWriter(out)
	defer func() {
		if err := writer.Flush(); err != nil {
			t.Error(err)
		}
	}()
	dec := gob.NewDecoder(bufio.NewReader(in))
	enc := gob.NewEncoder(writer)
	for i := 0; ; i++ {
		var c scavengeFixture
		if err := dec.Decode(&c); err == io.EOF {
			t.Logf("native huge page count %d; %d receipts", huge, i)
			return
		} else if err != nil {
			t.Fatal(err)
		}
		result := ""
		if c.Least == 0 || c.Least&(c.Least-1) != 0 || c.Least > 64 {
			if c.Mode == 0 {
				result = "bad m value"
			} else if c.Least == 0 || c.Least&(c.Least-1) != 0 {
				result = "min must be a non-zero power of 2"
			} else {
				result = "min too large"
			}
			cmd := exec.Command(os.Args[0], "-test.run=^TestGoLeanFatalScavenge$")
			cmd.Env = append(os.Environ(), fmt.Sprintf("GOLEAN_SCAVENGE_FATAL=%d %d", c.Mode, c.Least))
			text, err := cmd.CombinedOutput()
			if e, ok := err.(*exec.ExitError); !ok || e.ExitCode() != 2 || !strings.Contains(string(text), "fatal error: "+result) {
				t.Fatalf("fatal fixture: %v %s", err, text)
			}
		} else if c.Mode == 0 {
			result = strconv.FormatUint(runtime.GoLeanFillAligned(c.Word, c.Least), 10)
		} else {
			start, size := runtime.GoLeanScavengeBitmap(c.Allocated, c.Scavenged, c.Search, c.Least, c.Hint)
			result = fmt.Sprintf("%d:%d", start, size)
		}
		if err := enc.Encode(struct {
			Case   scavengeFixture
			Huge   uint64
			Result string
		}{c, huge, result}); err != nil {
			t.Fatal(err)
		}
	}
}
func TestGoLeanFatalScavenge(t *testing.T) {
	fixture := os.Getenv("GOLEAN_SCAVENGE_FATAL")
	if fixture == "" {
		t.Skip("requires subprocess fixture")
	}
	var mode int
	var minimum uint64
	if _, err := fmt.Sscan(fixture, &mode, &minimum); err != nil {
		t.Fatal(err)
	}
	if mode == 0 {
		runtime.GoLeanFillAligned(0, minimum)
	} else {
		runtime.GoLeanScavengeBitmap([8]uint64{}, [8]uint64{}, 0, minimum, 0)
	}
	t.Fatal("expected fatal scavenge validation")
}
