package comment

import "testing"

func TestGoLeanURLBytesReview(t *testing.T) {
	tests := []struct {
		c                 byte
		host, punct, path bool
	}{
		{'A', true, false, true},
		{'z', true, false, true},
		{'9', true, false, true},
		{'@', true, false, true},
		{':', true, true, false},
		{'?', false, true, false},
		{';', false, true, false},
		{'/', false, false, true},
		{'%', false, false, true},
		{0x80, false, false, false},
		{0xc1, false, false, false},
	}
	var hostFailures, punctFailures, pathFailures int
	for _, test := range tests {
		c := test.c
		host, punct, path := isHost(c), isPunct(c), isPath(c)
		if host != test.host || punct != test.punct || path != test.path {
			t.Fatalf("byte %#02x: Go memberships = (%t, %t, %t), want (%t, %t, %t)",
				c, host, punct, path, test.host, test.punct, test.path)
		}
		// Dropping the high bit before the host lookup incorrectly maps C1 to A.
		if isHost(c&0x7f) != test.host {
			hostFailures++
		}
		// Classifying only dot and colon drops question mark and semicolon.
		if (c == '.' || c == ':') != test.punct {
			punctFailures++
		}
		// Merging the punctuation and path sets accepts colon, question mark and semicolon.
		if (path || punct) != test.path {
			pathFailures++
		}
	}
	if hostFailures != 1 || punctFailures != 2 || pathFailures != 3 {
		t.Fatalf("mutant failures host=%d punctuation=%d path=%d, want 1, 2, 3",
			hostFailures, punctFailures, pathFailures)
	}
	t.Log("11 literal fixtures agreed; host, punctuation and path mutants failed 1, 2 and 3 fixtures")
}
