package token

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"
)

func stateFile(id int) *File {
	f := &File{name: fmt.Sprintf("f%d", id), base: id * 10}
	switch id {
	case 2:
		f.size, f.lines, f.infos = 4, []int{}, []lineInfo{}
	case 3:
		f.size, f.lines = 4, []int{0, 2}
		f.infos = []lineInfo{{Offset: 1, Filename: "alt", Line: 50, Column: 7}}
	}
	return f
}

func stateEntries(mask int) []*File {
	var files []*File
	for id := 1; id <= 3; id++ {
		if mask&(1<<(id-1)) != 0 {
			files = append(files, stateFile(id))
		}
	}
	return files
}

func stateData(f *File) serializedFile {
	return serializedFile{Name: f.name, Base: f.base, Size: f.size, Lines: f.lines, Infos: f.infos}
}

func stateSerialize(files []serializedFile) string {
	slice := func(nilSlice bool, parts []string) string {
		if nilSlice {
			return "-"
		}
		return "[" + strings.Join(parts, ",") + "]"
	}
	var records []string
	for _, f := range files {
		lines := make([]string, len(f.Lines))
		for i, line := range f.Lines {
			lines[i] = fmt.Sprint(line)
		}
		infos := make([]string, len(f.Infos))
		for i, info := range f.Infos {
			infos[i] = fmt.Sprintf("%d:%s:%d:%d", info.Offset, info.Filename, info.Line, info.Column)
		}
		records = append(records, fmt.Sprintf("%s,%d,%d,%s,%s", f.Name, f.Base, f.Size, slice(f.Lines == nil, lines), slice(f.Infos == nil, infos)))
	}
	return "(" + strings.Join(records, ";") + ")"
}

func stateID(f *File) int {
	if f == nil {
		return 0
	}
	return f.base / 10
}

func stateWire(s *FileSet) string {
	var files []serializedFile
	for f := range s.tree.all() {
		files = append(files, stateData(f))
	}
	return fmt.Sprintf("%d %d %s", s.base, stateID(s.last.Load()), stateSerialize(files))
}

func TestGoLeanFileSetState(t *testing.T) {
	var rows strings.Builder
	var counts [4]int
	for mask := range 8 {
		for cache := range 4 {
			if cache != 0 && mask&(1<<(cache-1)) == 0 {
				continue
			}
			appendCase := func(op, a, b, c int) {
				outcome := stateProfile(t, op, mask, cache, a, b, c)
				fmt.Fprintf(&rows, "%d %d %d %d %d %d|%s\n", op, mask, cache, a, b, c, outcome)
				counts[op]++
			}
			for a := range 4 {
				for b := range 4 {
					for c := range 4 {
						appendCase(0, a, b, c)
					}
				}
			}
			for incoming := range 8 {
				if mask&incoming != 0 {
					continue
				}
				for failure := range 2 {
					for _, base := range []int{1, 43} {
						appendCase(1, incoming, failure, base)
					}
				}
			}
			for failure := range 2 {
				appendCase(2, failure, 0, 0)
			}
			for pos := -1; pos <= 36; pos++ {
				appendCase(3, pos, 0, 0)
			}
		}
	}
	t.Logf("add=%d read=%d write=%d file=%d", counts[0], counts[1], counts[2], counts[3])
	if err := os.WriteFile(os.Getenv("GOLEAN_FILE_SET_STATE"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}

func stateProfile(t *testing.T, op, mask, cache, a, b, c int) string {
	s := NewFileSet()
	files := []*File{nil, stateFile(1), stateFile(2), stateFile(3)}
	for id := 1; id <= 3; id++ {
		if mask&(1<<(id-1)) != 0 {
			f := files[id]
			s.tree.add(f)
			s.base = f.base + f.size + 1
		}
	}
	s.last.Store(files[cache])
	callbackError := errors.New("callback")
	outcome := func(err error, failure bool) string {
		if failure {
			if err != callbackError {
				t.Fatalf("callback error identity was lost: %v", err)
			}
			return "callback"
		}
		if err != nil {
			t.Fatalf("unexpected callback error: %v", err)
		}
		return "ok"
	}
	switch op {
	case 0:
		var extra []*File
		for _, id := range []int{a, b, c} {
			if id != 0 {
				extra = append(extra, files[id])
				mask |= 1 << (id - 1)
			}
		}
		s.AddExistingFiles(extra...)
		for f := range s.tree.all() {
			if f != files[stateID(f)] {
				t.Fatalf("AddExistingFiles lost the identity of %s", f.name)
			}
			mask &^= 1 << (stateID(f) - 1)
		}
		if mask != 0 || s.last.Load() != files[cache] {
			t.Fatal("AddExistingFiles omitted entries or changed the cache")
		}
		return stateWire(s)
	case 1:
		calls := 0
		err := s.Read(func(value any) error {
			calls++
			ss := value.(*serializedFileSet)
			ss.Base = c
			for _, f := range stateEntries(a) {
				ss.Files = append(ss.Files, stateData(f))
			}
			if b == 1 {
				return callbackError
			}
			return nil
		})
		if calls != 1 {
			t.Fatalf("Read called decode %d times", calls)
		}
		return outcome(err, b == 1) + " " + stateWire(s)
	case 2:
		calls := 0
		var snapshot string
		before := stateWire(s)
		err := s.Write(func(value any) error {
			calls++
			ss := value.(serializedFileSet)
			snapshot = fmt.Sprintf("%d %s", ss.Base, stateSerialize(ss.Files))
			if !s.mutex.TryLock() {
				t.Fatal("Write held the set lock while calling encode")
			}
			s.mutex.Unlock()
			for _, entry := range ss.Files {
				if len(entry.Lines) != 0 {
					entry.Lines[0] = 999
				}
				if len(entry.Infos) != 0 {
					entry.Infos[0].Line = 999
				}
			}
			if a == 1 {
				return callbackError
			}
			return nil
		})
		if calls != 1 || stateWire(s) != before {
			t.Fatal("Write did not call encode once with detached slices")
		}
		return outcome(err, a == 1) + " " + snapshot + " " + stateWire(s)
	default:
		var expected *File
		for f := range s.tree.all() {
			if f.base <= a && a <= f.base+f.size {
				expected = f
			}
		}
		found := s.file(Pos(a))
		wantCache := expected
		if wantCache == nil {
			wantCache = files[cache]
		}
		if found != expected || s.last.Load() != wantCache {
			t.Fatalf("lookup or cache identity mismatch at %d", a)
		}
		return fmt.Sprintf("%d %s", stateID(found), stateWire(s))
	}
}
