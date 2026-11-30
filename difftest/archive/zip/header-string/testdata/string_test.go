package zip

import (
	"bufio"
	"encoding/gob"
	"io"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestGoLeanHeaderString(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_ZIP_HEADER_STRING"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	decoder := gob.NewDecoder(bufio.NewReader(file))
	zone := time.FixedZone("fixture", 19800)
	for row := 0; ; row++ {
		var c struct {
			Name, Want           string
			Wide                 uint64
			Legacy, Attrs        uint32
			Creator, Date, Clock uint16
			Seconds              int64
			Nanos                int32
			Modified             bool
		}
		if err := decoder.Decode(&c); err == io.EOF {
			return
		} else if err != nil {
			t.Fatal(err)
		}
		fh := &FileHeader{
			Name: c.Name, UncompressedSize64: c.Wide, UncompressedSize: c.Legacy, CreatorVersion: c.Creator,
			ExternalAttrs: c.Attrs, ModifiedDate: c.Date, ModifiedTime: c.Clock,
		}
		if c.Modified {
			fh.Modified = time.Unix(c.Seconds, int64(c.Nanos)).In(zone)
		}
		info := headerFileInfo{fh}
		got := info.String()
		encoded := make([]string, len(got))
		for i, b := range []byte(got) {
			encoded[i] = strconv.Itoa(int(b))
		}
		if strings.Join(encoded, ",") != c.Want {
			t.Fatalf("row %d, header %+v: Go %q, Lean bytes %q", row, fh, got, c.Want)
		}
	}
}
