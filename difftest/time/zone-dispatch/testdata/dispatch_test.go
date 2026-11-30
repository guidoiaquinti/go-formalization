package time_test

import (
	"archive/zip"
	"encoding/gob"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

func TestGoLeanZoneDispatch(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_TIME_ZONE_DISPATCH"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	t.Chdir(t.TempDir())
	for _, dir := range []string{"", ".zip", "upper.ZIP", "zones.zipx", "tzdata", "prefixtzdata", "upperTZDATA", "dir"} {
		for _, name := range []string{"Zone", "Other", "Sub/Zone"} {
			path := filepath.Join(dir, name)
			content := fmt.Sprintf("file:%s", path)
			if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, []byte(content), 0600); err != nil {
				t.Fatal(err)
			}
		}
	}
	for _, source := range []string{"zones.zip", "tzdata.zip"} {
		writeDispatchZip(t, source)
	}
	if err := os.WriteFile("bad.zip", []byte("not a ZIP record"), 0600); err != nil {
		t.Fatal(err)
	}
	dec := gob.NewDecoder(f)
	sentinel := errors.New("tzdata fixture error")
	for i := 0; ; i++ {
		var c struct {
			Mode         int
			Source, Name string
			Want         string
		}
		err := dec.Decode(&c)
		if err == io.EOF && i > 0 {
			t.Logf("%d direct Go cases", i)
			return
		}
		if err != nil {
			t.Fatal(err)
		}
		parts := strings.Split(c.Want, "|")
		args := make([]string, 0, len(parts)-1)
		for _, part := range parts[1:] {
			args = append(args, decodeDispatchOctets(t, part))
		}
		calls := 0
		success := strings.HasPrefix(c.Name, "Zone")
		got, err := time.GoLeanZoneDispatch(c.Mode, c.Source, c.Name, func(source, name string) ([]byte, error) {
			calls++
			if parts[0] != "tzdata" || source != args[0] || name != args[1] {
				t.Fatalf("row %d: unexpected tzdata call %q, %q for %q", i, source, name, c.Want)
			}
			if success {
				return []byte("tzdata:" + source + ":" + name), nil
			}
			return []byte("partial"), sentinel
		})
		var want, message string
		var wantErr error
		wantCalls := 0
		switch parts[0] {
		case "tzdata":
			wantCalls = 1
			want = "tzdata:" + args[0] + ":" + args[1]
			if !success {
				want, wantErr = "partial", sentinel
			}
		case "zip":
			path := filepath.Clean(args[0])
			switch path {
			case "bad.zip":
				message = "corrupt zip file " + args[0]
			case "zones.zip", "tzdata.zip":
				switch args[1] {
				case "Compressed":
					message = "unsupported compression for " + args[1] + " in " + args[0]
				case "Zone", "Other", "Sub/Zone":
					want = "zip:" + path + ":" + args[1]
				default:
					wantErr = syscall.ENOENT
				}
			default:
				wantErr = syscall.ENOENT
			}
		case "file":
			data, readErr := os.ReadFile(args[0])
			want = string(data)
			if pathErr, ok := readErr.(*os.PathError); ok {
				wantErr = pathErr.Err
			} else {
				wantErr = readErr
			}
		default:
			t.Fatalf("unexpected route %q", c.Want)
		}
		errMatches := err == wantErr
		if message != "" {
			errMatches = err != nil && err.Error() == message
		}
		if calls != wantCalls || string(got) != want || !errMatches {
			t.Fatalf("row %d %+v: got %q, %v, %d callback calls, want %q, %v%s, %d calls",
				i, c, got, err, calls, want, wantErr, message, wantCalls)
		}
	}
}

func writeDispatchZip(t *testing.T, path string) {
	t.Helper()
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	w := zip.NewWriter(f)
	for _, name := range []string{"Zone", "Other", "Sub/Zone", "Compressed"} {
		method := uint16(zip.Store)
		if name == "Compressed" {
			method = zip.Deflate
		}
		entry, err := w.CreateHeader(&zip.FileHeader{Name: name, Method: method})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := fmt.Fprintf(entry, "zip:%s:%s", path, name); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
}

func decodeDispatchOctets(t *testing.T, raw string) string {
	t.Helper()
	if raw == "" {
		return ""
	}
	var data []byte
	for _, n := range strings.Split(raw, ",") {
		value, err := strconv.ParseUint(n, 10, 8)
		if err != nil {
			t.Fatal(err)
		}
		data = append(data, byte(value))
	}
	return string(data)
}
