package tar

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"math/rand/v2"
	"os"
	"strings"
	"testing"
	"testing/fstest"
)

var (
	addFSWalkFailure = errors.New("scripted directory read error")
	addFSOpenFailure = errors.New("scripted regular file open error")
	addFSLinkFailure = errors.New("scripted symlink read error")
	addFSSinkFailure = errors.New("scripted archive sink error")
)

type addFSFixture struct {
	fstest.MapFS
	fault int
}

func (f addFSFixture) ReadDir(name string) ([]fs.DirEntry, error) {
	if (f.fault == 1 && name == ".") || (f.fault == 2 && name == "a") {
		return nil, addFSWalkFailure
	}
	return f.MapFS.ReadDir(name)
}

func (f addFSFixture) Open(name string) (fs.File, error) {
	if f.fault == 3 && name == "a/f" {
		return nil, addFSOpenFailure
	}
	return f.MapFS.Open(name)
}

func (f addFSFixture) ReadLink(name string) (string, error) {
	if f.fault == 4 && name == "a/l" {
		return "", addFSLinkFailure
	}
	return f.MapFS.ReadLink(name)
}

type addFSBoundedSink struct {
	bytes.Buffer
	budget int
}

func (w *addFSBoundedSink) Write(data []byte) (int, error) {
	n := min(len(data), w.budget-w.Len())
	w.Buffer.Write(data[:n])
	if n != len(data) {
		return n, addFSSinkFailure
	}
	return n, nil
}

func addFSError(err error) string {
	switch err {
	case nil:
		return "ok"
	case addFSWalkFailure:
		return "walk"
	case addFSOpenFailure:
		return "open"
	case addFSLinkFailure:
		return "link"
	case addFSSinkFailure:
		return "sink"
	}
	switch {
	case strings.HasPrefix(err.Error(), "archive/tar: missed writing "):
		return "missed"
	case err.Error() == "tar: cannot add non-regular file":
		return "type"
	default:
		return "unexpected:" + err.Error()
	}
}

func addFSDecode(t *testing.T, data []byte, complete bool) string {
	t.Helper()
	r := NewReader(bytes.NewReader(data))
	var entries []string
	for {
		hdr, err := r.Next()
		if err != nil {
			if complete && err != io.EOF {
				t.Fatalf("completed archive failed to read a header: %v", err)
			}
			break
		}
		payload, err := io.ReadAll(r)
		if err != nil {
			if complete {
				t.Fatalf("completed archive failed to read %s: %v", hdr.Name, err)
			}
			break
		}
		sum := 0
		for _, b := range payload {
			sum += int(b)
			if (hdr.Name == "a/f" && b != 'A') || (hdr.Name == "z" && b != 'B') {
				t.Fatalf("incorrect payload for %s", hdr.Name)
			}
		}
		entries = append(entries, fmt.Sprintf("%s:%d:%d:%d:%s:%d",
			hdr.Name, hdr.Typeflag, hdr.Size, hdr.Mode, hdr.Linkname, sum))
	}
	return strings.Join(entries, ",")
}

func TestGoLeanTarAddFS(t *testing.T) {
	file, err := os.Create(os.Getenv("GOLEAN_TAR_ADD_FS"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	out := bufio.NewWriter(file)
	add := func(mask, fault, budget, firstSize, lastSize, variant int) {
		t.Helper()
		fsys := addFSFixture{MapFS: make(fstest.MapFS), fault: fault}
		if mask&1 != 0 {
			target := "f"
			if variant%2 != 0 {
				target = "../z"
			}
			fsys.MapFS["a"] = &fstest.MapFile{Mode: fs.ModeDir | 0755}
			fsys.MapFS["a/f"] = &fstest.MapFile{Mode: fs.FileMode(0600 + variant), Data: bytes.Repeat([]byte{'A'}, firstSize)}
			fsys.MapFS["a/l"] = &fstest.MapFile{Mode: fs.ModeSymlink | 0777, Data: []byte(target)}
		}
		if mask&2 != 0 {
			mode := fs.FileMode(0640 + variant)
			if fault == 5 {
				mode |= fs.ModeSocket
			}
			fsys.MapFS["z"] = &fstest.MapFile{Mode: mode, Data: bytes.Repeat([]byte{'B'}, lastSize)}
		}
		sink := &addFSBoundedSink{budget: budget}
		writer := NewWriter(sink)
		addErr := writer.AddFS(fsys)
		before := sink.Len()
		closeErr := writer.Close()
		entries := addFSDecode(t, sink.Bytes(), closeErr == nil)
		fmt.Fprintf(out, "%d %d %d %d %d %d\t%s:%d:%s:%d[%s]\n", mask, fault, budget,
			firstSize, lastSize, variant, addFSError(addErr), before, addFSError(closeErr), sink.Len(), entries)
	}
	for mask := range 4 {
		for fault := range 6 {
			for _, budget := range []int{0, 511, 512, 513, 1023, 1024, 1025, 1536, 2048, 4096} {
				for _, size := range []int{0, 1, 511, 512, 513} {
					add(mask, fault, budget, size, size, size%8)
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 512))
		for range 16800 {
			add(random.IntN(4), random.IntN(6), random.IntN(4097), random.IntN(514),
				random.IntN(514), random.IntN(8))
		}
	}
	if err := out.Flush(); err != nil {
		t.Fatal(err)
	}
}
