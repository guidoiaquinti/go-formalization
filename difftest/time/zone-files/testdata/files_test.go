package time_test

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

func TestGoLeanZoneFiles(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_TIME_ZONE_FILES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	root := t.TempDir()
	pattern := make([]byte, 10485761)
	for i := range pattern {
		pattern[i] = byte(i % 251)
	}
	created := map[int]bool{}
	dec := gob.NewDecoder(file)
	for i := 0; ; i++ {
		var c struct {
			Mode, Size, Initial, Offset, Requested int
			Exists                                 bool
			Want                                   string
		}
		if err := dec.Decode(&c); err == io.EOF && i > 0 {
			t.Logf("%d direct Go rows", i)
			return
		} else if err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(root, "missing")
		data := pattern[:c.Size]
		if c.Exists {
			path = filepath.Join(root, fmt.Sprint(c.Size))
			if !created[c.Size] {
				if err := os.WriteFile(path, data, 0600); err != nil {
					t.Fatal(err)
				}
				created[c.Size] = true
			}
		}
		var got string
		if c.Mode == 1 {
			actual, err := time.GoLeanZoneReadFile(path)
			switch {
			case time.GoLeanZoneFileSizeError(path, err):
				if actual != nil || err.Error() != "time: file "+path+" is too large" {
					t.Fatalf("unexpected fileSizeError result %v, %v", len(actual), err)
				}
				got = "size"
			case err != nil:
				if actual != nil {
					t.Fatal("readFile returned data with an open error")
				}
				got = zoneFileError(t, err)
			case actual == nil:
				got = "nil"
			default:
				if !bytes.Equal(actual, data) {
					t.Fatalf("readFile differed at size %d", c.Size)
				}
				got = fmt.Sprint(len(actual))
			}
		} else {
			got = observeZoneFile(t, path, data, c.Initial, c.Offset, c.Requested)
		}
		if got != c.Want {
			t.Fatalf("row %d %+v: Go %q, Lean %q", i, c, got, c.Want)
		}
	}
}

func observeZoneFile(t *testing.T, path string, data []byte, initial, offset, requested int) string {
	t.Helper()
	fd, err := time.GoLeanZoneOpen(path)
	openText := "read-only"
	if err != nil {
		if fd != 0 {
			t.Fatalf("failed open returned fd %d", fd)
		}
		openText = zoneFileError(t, err)
		fd = ^uintptr(0)
	} else {
		defer func() {
			if fd != ^uintptr(0) {
				syscall.Close(int(fd))
			}
		}()
		if _, err := syscall.Write(int(fd), []byte{1}); err != syscall.EBADF {
			t.Fatalf("open did not create a read-only descriptor: %v", err)
		}
		if pos := seekZoneFile(t, fd, 0, io.SeekCurrent); pos != 0 {
			t.Fatalf("opened file starts at %d", pos)
		}
		seekZoneFile(t, fd, initial, io.SeekStart)
	}

	sentinel := bytes.Repeat([]byte{0xff}, requested)
	buf := bytes.Clone(sentinel)
	count, err := time.GoLeanZoneRead(fd, buf)
	var ordinary string
	if err != nil {
		ordinary = zoneFileError(t, err)
		checkZoneBytes(t, buf, sentinel, nil, 0, 0)
	} else {
		checkZoneBytes(t, buf, sentinel, data, initial, count)
		ordinary = fmt.Sprintf("%d:%d", count, seekZoneFile(t, fd, 0, io.SeekCurrent))
		seekZoneFile(t, fd, initial, io.SeekStart)
	}

	copy(buf, sentinel)
	err = time.GoLeanZonePreadn(fd, buf, offset)
	position := "-"
	count = 0
	if int(fd) >= 0 {
		next := seekZoneFile(t, fd, 0, io.SeekCurrent)
		position = fmt.Sprint(next)
		target := offset
		if offset < 0 {
			target += len(data)
		}
		if target >= 0 && (err == nil || err.Error() == "short read") {
			count = next - target
		}
		checkZoneBytes(t, buf, sentinel, data, target, count)
	} else {
		checkZoneBytes(t, buf, sentinel, nil, 0, 0)
	}
	positioned := fmt.Sprintf("%s:%d:%s", position, count, zoneFileError(t, err))

	time.GoLeanZoneClose(fd)
	closed := "open"
	if _, err := syscall.Seek(int(fd), 0, io.SeekCurrent); err != nil {
		closed = zoneFileError(t, err)
	}
	fd = ^uintptr(0)
	return fmt.Sprintf("%s|%s|%s|%s", openText, ordinary, positioned, closed)
}

func checkZoneBytes(t *testing.T, buf, sentinel, data []byte, start, count int) {
	t.Helper()
	if count < 0 || count > len(buf) {
		t.Fatalf("unexpected read count %d", count)
	}
	if count > 0 && (start < 0 || start+count > len(data) || !bytes.Equal(buf[:count], data[start:start+count])) {
		t.Fatalf("read copied unexpected bytes at %d, count %d", start, count)
	}
	if !bytes.Equal(buf[count:], sentinel[count:]) {
		t.Fatal("read changed the unfilled buffer suffix")
	}
}

func seekZoneFile(t *testing.T, fd uintptr, offset, whence int) int {
	t.Helper()
	next, err := syscall.Seek(int(fd), int64(offset), whence)
	if err != nil {
		t.Fatal(err)
	}
	return int(next)
}

func zoneFileError(t *testing.T, err error) string {
	t.Helper()
	switch err {
	case nil:
		return "ok"
	case syscall.ENOENT:
		return "ENOENT"
	case syscall.EBADF:
		return "EBADF"
	case syscall.EINVAL:
		return "EINVAL"
	default:
		if err.Error() == "short read" {
			return "short read"
		}
		t.Fatalf("unexpected error identity or message: %v", err)
		return ""
	}
}
