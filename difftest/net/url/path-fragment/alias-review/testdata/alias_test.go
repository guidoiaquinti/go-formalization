package url

import "testing"

func TestGoLeanBadSetPathReview(t *testing.T) {
	cases := []struct {
		raw      string
		wantPath string
		wantRaw  string
		wantErr  error
	}{
		{"/x%2Fy", "/x/y", "/x%2Fy", nil},
		{"/x%20y", "/x y", "", nil},
		{"/x%ZZ", "old", "old-raw", EscapeError("%ZZ")},
	}

	clearRaw := func(u *URL, raw string) error {
		if err := badSetPath(u, raw); err != nil {
			return err
		}
		u.RawPath = ""
		return nil
	}
	mismatches := func(set func(*URL, string) error) int {
		count := 0
		for _, c := range cases {
			u := URL{Path: "old", RawPath: "old-raw", Host: "example.test"}
			err := set(&u, c.raw)
			if err != c.wantErr || u.Path != c.wantPath || u.RawPath != c.wantRaw || u.Host != "example.test" {
				count++
			}
		}
		return count
	}
	if got := mismatches(badSetPath); got != 0 {
		t.Errorf("Go mismatches = %d, want 0", got)
	}
	if got := mismatches(clearRaw); got != 1 {
		t.Errorf("always clear RawPath mutant mismatches = %d, want 1", got)
	}
}
