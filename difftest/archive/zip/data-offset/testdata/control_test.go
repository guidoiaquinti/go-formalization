package zip

import (
	"bytes"
	"testing"
)

func TestGoLeanDataOffsetReview(t *testing.T) {
	var archive [39]byte
	copy(archive[9:], "PK\x03\x04")
	archive[9+26], archive[9+27] = 1, 2
	archive[9+28], archive[9+29] = 3, 4
	f := &File{zipr: bytes.NewReader(archive[:]), headerOffset: 9}
	const want = 9 + 30 + 513 + 1027
	got, err := f.DataOffset()
	if err != nil || got != want {
		t.Fatalf("Go offset = %d, %v; want %d", got, err, want)
	}
	mutant := 9 + 30 + int(archive[9+26])*256 + int(archive[9+27]) +
		int(archive[9+28])*256 + int(archive[9+29])
	if mutant != 1069 || mutant == want {
		t.Fatalf("big-endian mutant offset = %d; want 1069 and a mismatch", mutant)
	}

	const wantBody = 30 + 513 + 1027
	body, err := f.findBodyOffset()
	if err != nil || body != wantBody {
		t.Fatalf("Go body offset = %d, %v; want %d", body, err, wantBody)
	}
	absoluteMutant := f.headerOffset + body
	if absoluteMutant != 1579 || absoluteMutant == wantBody {
		t.Fatalf("absolute-offset mutant = %d; want 1579 and a mismatch", absoluteMutant)
	}
	t.Logf("DataOffset rejected big-endian mutant %d; findBodyOffset rejected absolute-offset mutant %d", mutant, absoluteMutant)
}
