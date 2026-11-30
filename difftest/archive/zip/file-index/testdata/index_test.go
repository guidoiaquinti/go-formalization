package zip

import (
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"testing"
)

func indexOctets(s string) string {
	fields := make([]string, len(s))
	for i, b := range []byte(s) {
		fields[i] = strconv.Itoa(int(b))
	}
	return strings.Join(fields, ",")
}

func flagDigit(value bool) int {
	if value {
		return 1
	}
	return 0
}

func TestGoLeanZipFileIndex(t *testing.T) {
	entryWithSlash := &Reader{fileList: []fileListEntry{{name: "a/", isDir: true}}}
	if got := entryWithSlash.openLookup("a"); got != &entryWithSlash.fileList[0] {
		t.Fatal("openLookup missed a stored trailing slash")
	}

	f, err := os.Open(os.Getenv("GOLEAN_ZIP_FILE_INDEX"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(f)
	for i := 0; ; i++ {
		var c struct {
			Query string
			Names []string
			Want  string
		}
		if err := dec.Decode(&c); err == io.EOF && i > 0 {
			t.Logf("%d direct Go cases", i)
			return
		} else if err != nil {
			t.Fatal(err)
		}
		r := &Reader{}
		ids := make(map[*File]int)
		for index, name := range c.Names {
			f := &File{FileHeader: FileHeader{Name: name}}
			r.File = append(r.File, f)
			ids[f] = index
		}
		r.initFileList()
		if r.fileList == nil {
			t.Fatalf("row %d: unexpectedly nil initialized index", i)
		}
		fields := make([]string, 0, len(r.fileList))
		for _, e := range r.fileList {
			id := "-"
			if e.file != nil {
				number, ok := ids[e.file]
				if !ok {
					t.Fatalf("row %d: index points to a foreign file", i)
				}
				id = strconv.Itoa(number)
			}
			fields = append(fields, fmt.Sprintf("%s:%s:%d:%d", indexOctets(e.name), id,
				flagDigit(e.isDir), flagDigit(e.isDup)))
		}
		result := "-"
		if e := r.openLookup(c.Query); e == dotFile {
			result = "root"
		} else if e != nil {
			for j := range r.fileList {
				if e == &r.fileList[j] {
					result = strconv.Itoa(j)
					break
				}
			}
			if result == "-" {
				t.Fatalf("row %d: lookup returned a foreign entry", i)
			}
		}
		matches := r.openReadDir(c.Query)
		start := cap(r.fileList) - cap(matches)
		if matches == nil || start < 0 || start+len(matches) > len(r.fileList) {
			t.Fatalf("row %d: invalid directory slice", i)
		}
		if len(matches) != 0 && &matches[0] != &r.fileList[start] {
			t.Fatalf("row %d: directory slice does not alias calculated bounds", i)
		}
		got := fmt.Sprintf("%s|%s|%s|%d:%d", indexOctets(toValidName(c.Query)),
			strings.Join(fields, ";"), result, start, start+len(matches))
		if got != c.Want {
			t.Fatalf("row %d %+v: Go %q, Lean %q", i, c, got, c.Want)
		}
	}
}
