package zip

import (
	"encoding/gob"
	"fmt"
	"io"
	"io/fs"
	"os"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"
)

type goleanFileInfoHeaderFixture struct {
	Name          string
	Size, Seconds int64
	Nanos, Offset int
	Mode          uint32
	Want          string
}

type goleanFileInfo struct {
	fs.FileInfo
	c     goleanFileInfoHeaderFixture
	calls []string
}

func (fi *goleanFileInfo) Name() string {
	fi.calls = append(fi.calls, "name")
	return fi.c.Name
}
func (fi *goleanFileInfo) Size() int64 {
	fi.calls = append(fi.calls, "size")
	return fi.c.Size
}
func (fi *goleanFileInfo) Mode() fs.FileMode {
	fi.calls = append(fi.calls, "mode")
	return fs.FileMode(fi.c.Mode)
}
func (fi *goleanFileInfo) ModTime() time.Time {
	fi.calls = append(fi.calls, "modified")
	return time.Unix(fi.c.Seconds, int64(fi.c.Nanos)).In(time.FixedZone("fixture", fi.c.Offset))
}

func TestGoLeanFileInfoHeader(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_ZIP_FILE_INFO_HEADER"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	decoder := gob.NewDecoder(file)
	for row := 0; ; row++ {
		var c goleanFileInfoHeaderFixture
		if err := decoder.Decode(&c); err == io.EOF {
			return
		} else if err != nil {
			t.Fatal(err)
		}
		fi := &goleanFileInfo{c: c}
		header, err := FileInfoHeader(fi)
		if err != nil || header == nil {
			t.Fatalf("row %d returned %v, %v", row, header, err)
		}
		if !reflect.DeepEqual(fi.calls, []string{"size", "name", "modified", "mode"}) {
			t.Fatalf("row %d: callback order %v", row, fi.calls)
		}
		if header.Modified.Location() != time.UTC {
			t.Fatalf("row %d: Modified is not UTC", row)
		}
		unused := *header
		unused.Name = ""
		unused.UncompressedSize64 = 0
		unused.UncompressedSize = 0
		unused.Modified = time.Time{}
		unused.ModifiedDate = 0
		unused.ModifiedTime = 0
		unused.CreatorVersion = 0
		unused.ExternalAttrs = 0
		if !reflect.DeepEqual(unused, FileHeader{}) {
			t.Fatalf("row %d: unexpected fields %+v", row, unused)
		}
		name := make([]string, len(header.Name))
		for i, b := range []byte(header.Name) {
			name[i] = strconv.Itoa(int(b))
		}
		got := fmt.Sprintf("%d:%d:%d:%d:%d:%d:%d:%d:%s",
			header.UncompressedSize64, header.UncompressedSize, header.Modified.Unix(), header.Modified.Nanosecond(),
			header.ModifiedDate, header.ModifiedTime, header.CreatorVersion, header.ExternalAttrs, strings.Join(name, ","))
		if got != c.Want {
			t.Fatalf("row %d: Go %q, Lean %q", row, got, c.Want)
		}
	}
}
