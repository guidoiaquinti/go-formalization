package gob

import (
	"math"
	"testing"
)

func TestGoLeanGobEncoderNameReview(t *testing.T) {
	ids := []typeId{math.MinInt32, -1, 0, 1, math.MaxInt32}
	names := []string{"", "\x00A\xffé\n", "  名\x00  "}
	for _, id := range ids {
		for _, name := range names {
			d := gobEncoderType{CommonType{Name: name, Id: id}}
			if got := d.string(); got != name {
				t.Fatalf("ID %d: got bytes %x, want %x", id, got, name)
			}
			if d.Id != id || d.Name != name {
				t.Fatalf("ID %d and bytes %x changed to ID %d and bytes %x", id, name, d.Id, d.Name)
			}
			d.Name = "changed\xfe\x00"
			if got := d.string(); got != "changed\xfe\x00" {
				t.Fatalf("ID %d: renamed descriptor returned bytes %x", id, got)
			}
		}
	}
	t.Logf("%d independent descriptor calls checked", len(ids)*len(names)*2)
}
