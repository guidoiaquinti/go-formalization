package doc

import (
	"encoding/json"
	"os"
	"slices"
	"testing"
)

func TestGoLeanDocSortedKeys(t *testing.T) {
	var cases []struct {
		Keys   [][]byte
		Values []int
		Want   [][]byte
	}
	data, err := os.ReadFile(os.Getenv("GOLEAN_DOC_SORTED_KEYS_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	for row, fixture := range cases {
		var m map[string]int
		if fixture.Keys != nil {
			m = make(map[string]int, len(fixture.Keys))
			for i, key := range fixture.Keys {
				m[string(key)] = fixture.Values[i]
			}
		}
		want := make([]string, len(fixture.Want))
		for i, key := range fixture.Want {
			want[i] = string(key)
		}
		got := sortedKeys(m)
		if got == nil || !slices.Equal(got, want) {
			t.Fatalf("case %d: got %q (nil=%t), want %q", row, got, got == nil, want)
		}
	}
	t.Logf("%d pinned sortedKeys cases", len(cases))
}
