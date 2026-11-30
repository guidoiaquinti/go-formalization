package big

import (
	"bytes"
	"encoding/gob"
	"io"
	"os"
	"os/exec"
	"testing"
)

func TestGoLeanNatDebug(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_NAT_DEBUG"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	d := gob.NewDecoder(f)
	child := os.Getenv("GOLEAN_NAT_DEBUG_TRACE_CHILD") == "1"
	var expected bytes.Buffer
	for row := 0; ; row++ {
		var c struct{ Value, Name, Want string }
		if err := d.Decode(&c); err != nil {
			if err != io.EOF || row == 0 {
				t.Fatal(err)
			}
			if !child {
				t.Logf("%d pinned debug pair rows", row)
			}
			break
		}
		x, ok := new(Int).SetString(c.Value, 10)
		if !ok {
			t.Fatal(c.Value)
		}
		if child {
			trace(c.Name, x)
			continue
		}
		if got := ifmt(x); got != c.Want || x.String() != c.Value {
			t.Fatalf("row %d %+v got %q or changed input", row, c, got)
		}
		expected.WriteString(c.Name + "=" + c.Want + "\n")
	}
	if child {
		return
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestGoLeanNatDebug$")
	cmd.Env = append(os.Environ(), "GOLEAN_NAT_DEBUG_TRACE_CHILD=1")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if log, err := cmd.Output(); err != nil {
		t.Fatalf("trace child: %v, %s", err, log)
	}
	if !bytes.Equal(stderr.Bytes(), expected.Bytes()) {
		t.Fatalf("trace stream differs (%d bytes got, %d want)", stderr.Len(), expected.Len())
	}
}
