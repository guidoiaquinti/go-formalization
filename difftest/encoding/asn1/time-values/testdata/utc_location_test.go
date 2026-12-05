package asn1_test

import (
	"archive/zip"
	"encoding/asn1"
	"io"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func loadPinnedAmsterdam(t *testing.T) *time.Location {
	t.Helper()
	data, err := zip.OpenReader(filepath.Join(runtime.GOROOT(), "lib", "time", "zoneinfo.zip"))
	if err != nil {
		t.Fatal(err)
	}
	defer data.Close()
	reader, err := data.Open("Europe/Amsterdam")
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	bytes, err := io.ReadAll(reader)
	if err != nil {
		t.Fatal(err)
	}
	loc, err := time.LoadLocationFromTZData("Europe/Amsterdam", bytes)
	if err != nil {
		t.Fatal(err)
	}
	return loc
}

func TestUTCTimeLocalOffsetReplay(t *testing.T) {
	amsterdam := loadPinnedAmsterdam(t)
	saved := time.Local
	defer func() { time.Local = saved }()
	const text = "550423191933+0200"
	encoded := append([]byte{asn1.TagUTCTime, byte(len(text))}, text...)
	decode := func(loc *time.Location) time.Time {
		time.Local = loc
		var got time.Time
		rest, err := asn1.Unmarshal(encoded, &got)
		if len(rest) != 0 || err != nil {
			t.Fatalf("Unmarshal: rest=%x err=%v", rest, err)
		}
		return got
	}
	expect := time.Date(1955, time.April, 23, 17, 19, 33, 0, time.UTC)
	control := decode(time.UTC)
	if !control.Equal(expect) {
		t.Fatalf("UTC-local control = %v, want instant %v", control, expect)
	}
	got := decode(amsterdam)
	_, offset := got.Zone()
	// The explicit +0200 denotes the same instant regardless of time.Local.
	// Preserve the pinned disagreement so that a future fix triggers review.
	if wantPinned := expect.Add(time.Hour); !got.Equal(wantPinned) || offset != 3600 {
		t.Fatalf("pinned disagreement changed: Amsterdam-local result %v, want %v at +0100", got, wantPinned)
	}
}
