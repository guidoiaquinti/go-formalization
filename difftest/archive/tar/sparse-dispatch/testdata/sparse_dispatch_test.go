package tar

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanSparseDispatch(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_TAR_SPARSE_DISPATCH_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	var cases []struct {
		Mode    int
		Size    int64
		Entries []sparseEntry
		Want    string
	}
	if err := json.NewDecoder(file).Decode(&cases); err != nil {
		t.Fatal(err)
	}
	render := func(entries []sparseEntry, err error) string {
		switch err {
		case ErrHeader:
			return "header"
		case io.ErrUnexpectedEOF:
			return "unexpected EOF"
		case nil:
			if entries == nil {
				return "none"
			}
			pairs := make([]string, len(entries))
			for j, entry := range entries {
				pairs[j] = fmt.Sprintf("%d:%d", entry.Offset, entry.Length)
			}
			return "ok:" + strings.Join(pairs, ",")
		default:
			return err.Error()
		}
	}
	for i, tc := range cases {
		var raw, extended block
		var metadata formatter
		direct := tc.Mode < 5 || tc.Mode == 8
		format := FormatGNU
		if tc.Mode == 1 {
			format = FormatUSTAR
		}
		metadata.formatNumeric(raw.toGNU().realSize(), tc.Size)
		if tc.Mode == 2 {
			raw.toGNU().realSize()[0] = 'x'
		}
		target := raw.toGNU().sparse()
		if tc.Mode == 8 {
			target = extended.toSparse()
		}
		for j, entry := range tc.Entries {
			metadata.formatNumeric(target.entry(j).offset(), entry.Offset)
			metadata.formatNumeric(target.entry(j).length(), entry.Length)
		}
		if tc.Mode == 4 {
			raw.toGNU().sparse().entry(0).offset()[0] = 'x'
		}
		var input []byte
		if tc.Mode == 3 || tc.Mode == 8 {
			raw.toGNU().sparse().isExtended()[0] = 1
			input = extended[:]
			if tc.Mode == 3 {
				input = input[:1]
			}
		}
		raw.setFormat(format)
		newHeader := func() Header {
			hdr := Header{Name: "original", Size: 7, Format: FormatUSTAR | FormatPAX | FormatGNU, Typeflag: TypeReg}
			if direct {
				hdr.Typeflag = TypeGNUSparse
				return hdr
			}
			if tc.Mode == 7 {
				hdr.Typeflag = TypeDir
			}
			if tc.Mode == 6 {
				hdr.PAXRecords = map[string]string{paxGNUSparseMajor: "2", paxGNUSparseMinor: "0"}
				return hdr
			}
			var fields []string
			for _, entry := range tc.Entries {
				fields = append(fields, strconv.FormatInt(entry.Offset, 10), strconv.FormatInt(entry.Length, 10))
			}
			hdr.PAXRecords = map[string]string{paxGNUSparseMajor: "0", paxGNUSparseMinor: "1", paxGNUSparseName: "renamed",
				paxGNUSparseSize: strconv.FormatInt(tc.Size, 10), paxGNUSparseNumBlocks: strconv.Itoa(len(tc.Entries)), paxGNUSparseMap: strings.Join(fields, ",")}
			return hdr
		}
		src := bytes.NewReader(input)
		reg := &regFileReader{r: src, nb: int64(len(input))}
		tr := Reader{r: src, curr: reg}
		old := "-"
		if direct {
			blockCopy := raw
			hdr := newHeader()
			result, err := tr.readOldGNUSparseMap(&hdr, &blockCopy)
			old = render(result, err)
			src.Reset(input)
		}
		hdr := newHeader()
		err := tr.handleSparseFile(&hdr, &raw)
		var holes []sparseEntry
		if sparse, ok := tr.curr.(*sparseFileReader); ok {
			holes = sparse.sp
			if sparse.fr != reg || sparse.pos != 0 {
				t.Fatalf("case %d: unexpected sparse reader state", i)
			}
		} else if tr.curr != reg {
			t.Fatalf("case %d: reader unexpectedly replaced", i)
		}
		got := fmt.Sprintf("%s|%s|%d|%s|%d|%d", old, render(holes, err), len(input)-src.Len(), hdr.Name, hdr.Size, hdr.Format)
		if got != tc.Want {
			t.Fatalf("case %d mode %d size %d: got %q, want %q", i, tc.Mode, tc.Size, got, tc.Want)
		}
	}
}
