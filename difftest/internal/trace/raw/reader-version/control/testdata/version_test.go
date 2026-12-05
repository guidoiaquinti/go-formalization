package raw

import (
	"internal/trace/version"
	"testing"
)

func TestGoLeanReaderVersionControl(t *testing.T) {
	inputs := [...]version.Version{0, 11, 22, 26, 255, 1 << 16, 1 << 31, ^version.Version(0)}
	readers := []struct {
		name string
		read func(version.Version) version.Version
	}{
		{"Reader.Version", func(v version.Version) version.Version { return (&Reader{v: v}).Version() }},
		{"TextReader.Version", func(v version.Version) version.Version { return (&TextReader{v: v}).Version() }},
	}
	for _, reader := range readers {
		t.Run(reader.name, func(t *testing.T) {
			var mismatches [3]int
			for _, input := range inputs {
				got := reader.read(input)
				results := [...]version.Version{got, version.Current, version.Version(uint8(got))}
				for i, result := range results {
					if result != input {
						mismatches[i]++
					}
				}
			}
			if want := [3]int{0, 7, 3}; mismatches != want {
				t.Fatalf("real, constant-current, and narrow accessor mismatches: %v, want %v", mismatches, want)
			}
		})
	}
}
