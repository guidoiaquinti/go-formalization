package time_test

import (
	"encoding/gob"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

func TestGoLeanTimeZoneZip(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_TIME_ZONE_ZIP"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dir := t.TempDir()
	path := filepath.Join(dir, "zoneinfo.zip")
	missing := filepath.Join(dir, "missing.zip")
	dec := gob.NewDecoder(f)
	for i := 0; ; i++ {
		var c struct {
			Present bool
			Name    string
			Archive []byte
			Want    string
		}
		if err := dec.Decode(&c); err == io.EOF && i > 0 {
			t.Logf("%d direct pinned zone ZIP rows", i)
			return
		} else if err != nil {
			t.Fatal(err)
		}
		filename := missing
		if c.Present {
			if err := os.WriteFile(path, c.Archive, 0600); err != nil {
				t.Fatal(err)
			}
			filename = path
		}
		bytes, err := time.GoLeanLoadZoneZip(filename, c.Name)
		var got string
		switch {
		case err == nil:
			if bytes == nil {
				t.Fatal("successful read returned nil bytes")
			}
			values := make([]string, len(bytes))
			for i, b := range bytes {
				values[i] = strconv.Itoa(int(b))
			}
			got = "data:" + strings.Join(values, ",")
		case bytes != nil:
			t.Fatal("failed read returned data")
		case err == syscall.ENOENT:
			got = "missing"
		case err.Error() == "corrupt zip file "+filename:
			got = "corrupt"
		case err.Error() == "unsupported compression for "+c.Name+" in "+filename:
			got = "compressed"
		default:
			t.Fatalf("unexpected error identity or text %v", err)
		}
		if got != c.Want {
			t.Fatalf("row %d for %q got %q, want %q", i, c.Name, got, c.Want)
		}
	}
}
