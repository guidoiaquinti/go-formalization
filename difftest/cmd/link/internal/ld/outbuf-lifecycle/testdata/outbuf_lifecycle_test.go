package ld

import (
	"bufio"
	"bytes"
	"cmd/internal/sys"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func lifecycleBytes(data []byte) string {
	strs := make([]string, len(data))
	for i, value := range data {
		strs[i] = strconv.Itoa(int(value))
	}
	return "[" + strings.Join(strs, ",") + "]"
}

func lifecycleErrorClose(out *OutBuf) (code int) {
	defer func() {
		if failure := recover(); failure != nil {
			if failure != viewCloseError {
				panic(failure)
			}
			code = 5
		}
	}()
	out.ErrorClose()
	return 0
}

func TestGoLeanLinkerOutBufLifecycle(t *testing.T) {
	file, err := os.Create(os.Getenv("GOLEAN_LINKER_OUTBUF_LIFECYCLE"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	out := bufio.NewWriter(file)
	dir := t.TempDir()
	path := filepath.Join(dir, "bytes")
	missing := filepath.Join(dir, "missing", "bytes")
	add := func(pre, available, closeKind, view, offset int, heap []byte) {
		t.Helper()
		if err := os.WriteFile(path, []byte{5, 6, 7}, 0600); err != nil {
			t.Fatal(err)
		}
		buf := &OutBuf{arch: sys.ArchAMD64, name: "previous", off: int64(offset), heap: bytes.Clone(heap)}
		if pre != 0 {
			flags := os.O_RDWR
			if pre == 2 {
				flags = os.O_RDONLY
			}
			buf.f, err = os.OpenFile(path, flags, 0)
			if err != nil {
				t.Fatal(err)
			}
			if pre == 3 {
				if err := buf.f.Close(); err != nil {
					t.Fatal(err)
				}
			}
		}
		defer buf.ErrorClose()
		name := path
		if available == 0 {
			name = missing
		}
		oldHandle := buf.f
		openCode := 0
		if err := buf.Open(name); err != nil {
			switch {
			case err.Error() == "cannot open more than one file":
				openCode = 1
			case errors.Is(err, os.ErrNotExist):
				openCode = 2
			default:
				t.Fatal(err)
			}
		}
		if openCode != 0 && buf.f != oldHandle {
			t.Fatal("failed Open changed the handle")
		}
		render := func(code int, current *OutBuf) string {
			hasHandle := 0
			if current.f != nil {
				hasHandle = 1
			}
			name := 1
			switch current.name {
			case path:
				name = 2
			case "previous":
			default:
				t.Fatalf("unexpected output name %q", current.name)
			}
			disk, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			return fmt.Sprintf("%d:%d:%d:%d:%s:%s", code, hasHandle, name, current.off, lifecycleBytes(current.heap), lifecycleBytes(disk))
		}
		opened := render(openCode, buf)
		current := buf
		if view == 1 {
			current = buf.View(uint64(buf.Offset()))
		}
		handle := current.f
		closeCode := 0
		if closeKind == 1 {
			closeCode = lifecycleErrorClose(current)
		} else if err := current.Close(); err != nil {
			if err == viewCloseError {
				closeCode = 3
			} else {
				var pathErr *os.PathError
				if !errors.As(err, &pathErr) {
					t.Fatal(err)
				}
				closeCode = 4
			}
		}
		if closeCode == 0 && handle != nil {
			if _, err := handle.Stat(); !errors.Is(err, os.ErrClosed) {
				t.Fatalf("successful close retained a live file handle: %v", err)
			}
		}
		if view == 1 && buf.f != nil && pre != 3 {
			if _, err := buf.f.Stat(); err != nil {
				t.Fatalf("closing a view changed its owner handle: %v", err)
			}
		}
		fmt.Fprintf(out, "%d %d %d %d %d", pre, available, closeKind, view, offset)
		for _, b := range heap {
			fmt.Fprintf(out, " %d", b)
		}
		fmt.Fprintf(out, "\t%s|%s\n", opened, render(closeCode, current))
	}
	heaps := [][]byte{nil, {0}, {255}, {0, 0}, {0, 255}, {255, 0}, {255, 255}}
	for pre := range 4 {
		for available := range 2 {
			for closeKind := range 2 {
				for view := range 2 {
					for _, offset := range []int{0, 1, 7} {
						for _, heap := range heaps {
							add(pre, available, closeKind, view, offset, heap)
						}
					}
				}
			}
		}
	}
	creation := NewOutBuf(sys.ArchAMD64)
	createdPath := filepath.Join(dir, "created")
	if err := creation.Open(createdPath); err != nil {
		t.Fatal(err)
	}
	defer creation.ErrorClose()
	if _, err := creation.Write([]byte("new")); err != nil {
		t.Fatal(err)
	}
	if err := creation.Close(); err != nil {
		t.Fatal(err)
	}
	if data, err := os.ReadFile(createdPath); err != nil || string(data) != "new" {
		t.Fatalf("new output file contains %q, err %v", data, err)
	}
	if err := out.Flush(); err != nil {
		t.Fatal(err)
	}
}
