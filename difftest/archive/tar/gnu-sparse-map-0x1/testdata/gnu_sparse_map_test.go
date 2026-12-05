package tar

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"
)

func TestGoLeanGNUSparseMap0x1(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_TAR_SPARSE_0X1_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	var cases []struct{ Count, Map, Want string }
	if err := json.NewDecoder(file).Decode(&cases); err != nil {
		t.Fatal(err)
	}
	for i, tc := range cases {
		result, err := readGNUSparseMap0x1(map[string]string{paxGNUSparseNumBlocks: tc.Count, paxGNUSparseMap: tc.Map})
		var got string
		switch err {
		case ErrHeader:
			if result != nil {
				t.Fatalf("case %d: error returned entries", i)
			}
			got = "header"
		case nil:
			if result == nil {
				t.Fatalf("case %d: successful result should be an allocated slice", i)
			}
			pairs := make([]string, len(result))
			for j, entry := range result {
				pairs[j] = fmt.Sprintf("%d:%d", entry.Offset, entry.Length)
			}
			got = "ok|" + strings.Join(pairs, ",")
		default:
			t.Fatalf("case %d: unexpected error %v", i, err)
		}
		if got != tc.Want {
			t.Fatalf("case %d: got %q, want %q", i, got, tc.Want)
		}
	}
}
