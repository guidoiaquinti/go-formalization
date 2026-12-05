package tar

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
	"testing"
)

func TestGoLeanGNUSparsePAX(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_TAR_SPARSE_PAX_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	var cases []struct {
		Major, Minor, Name, Size, RealSize, Count, Map, Data string
		Length                                               int
		Want                                                 string
	}
	if err := json.NewDecoder(file).Decode(&cases); err != nil {
		t.Fatal(err)
	}
	render := func(entries sparseDatas, err error) string {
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
		data := make([]byte, tc.Length)
		copy(data, tc.Data)
		source := bytes.NewReader(data)
		direct, err := readGNUSparseMap1x0(source)
		directOffset := tc.Length - source.Len()
		source.Reset(data)
		tr := Reader{curr: &regFileReader{r: source, nb: int64(tc.Length)}}
		hdr := Header{Name: "original", Size: 7, Format: FormatUSTAR | FormatPAX, PAXRecords: map[string]string{
			paxGNUSparseMajor: tc.Major, paxGNUSparseMinor: tc.Minor, paxGNUSparseName: tc.Name,
			paxGNUSparseSize: tc.Size, paxGNUSparseRealSize: tc.RealSize, paxGNUSparseNumBlocks: tc.Count, paxGNUSparseMap: tc.Map,
		}}
		entries, err2 := tr.readGNUSparsePAXHeaders(&hdr)
		got := fmt.Sprintf("%s|%d|%s|%d|%s|%d|%d", render(direct, err), directOffset, render(entries, err2), tc.Length-source.Len(), hdr.Name, hdr.Size, hdr.Format)
		if got != tc.Want {
			t.Fatalf("case %d: got %q, want %q", i, got, tc.Want)
		}
	}
}
