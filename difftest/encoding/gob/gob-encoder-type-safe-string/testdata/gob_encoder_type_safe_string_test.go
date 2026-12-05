package gob

import (
	"fmt"
	"maps"
	"os"
	"strings"
	"testing"
)

func TestGoLeanGobEncoderTypeSafeString(t *testing.T) {
	typeLock.Lock()
	defer typeLock.Unlock()
	original := idToTypeSlice
	defer func() {
		clear(idToTypeSlice[len(original):])
		idToTypeSlice = original
	}()

	names := []string{
		"", "Encoder", "go/shape", " name ", "a\x00b", "a\n\tb",
		"節", "é", "e\u0301", "🙂", "\xff\xfe", strings.Repeat("name", 64),
	}
	for value := range 256 {
		names = append(names, string([]byte{byte(value)}))
	}
	var rows strings.Builder
	for _, name := range names {
		for _, registered := range []bool{false, true} {
			descriptor := &gobEncoderType{CommonType{Name: name}}
			if registered {
				descriptor = newGobEncoderType(name)
			}
			id, before := descriptor.Id, len(idToTypeSlice)
			for profile := range 10 {
				root, other := -1, -1
				var seen map[typeId]bool
				if profile != 0 {
					root, other = (profile-1)/3, (profile-1)%3
					seen = make(map[typeId]bool)
					if root != 0 {
						seen[id] = root == 2
					}
					if other != 0 {
						seen[-1] = other == 2
					}
				}
				expected := maps.Clone(seen)
				result := descriptor.safeString(seen)
				if result != name || descriptor.Name != name || descriptor.Id != id ||
					len(idToTypeSlice) != before || !maps.Equal(seen, expected) {
					t.Fatalf("registered=%t name=%q profile=%d: got string %q and state %v, want state %v",
						registered, name, profile, result, seen, expected)
				}
				fmt.Fprint(&rows, id, " ", root, " ", other)
				for index := range len(name) {
					fmt.Fprint(&rows, " ", name[index])
				}
				if seen == nil {
					fmt.Fprint(&rows, "|nil")
				} else {
					fmt.Fprint(&rows, "|")
					for _, key := range []typeId{id, -1} {
						switch value, ok := seen[key]; {
						case !ok:
							fmt.Fprint(&rows, "0")
						case !value:
							fmt.Fprint(&rows, "1")
						default:
							fmt.Fprint(&rows, "2")
						}
					}
				}
				for index := range len(result) {
					fmt.Fprint(&rows, " ", result[index])
				}
				fmt.Fprintln(&rows)
			}
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_GOB_GOB_ENCODER_TYPE_SAFE_STRING"), []byte(rows.String()), 0o600); err != nil {
		t.Fatal(err)
	}
}
