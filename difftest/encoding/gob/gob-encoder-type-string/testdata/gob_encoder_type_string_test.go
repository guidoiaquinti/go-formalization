package gob

import (
	"fmt"
	"os"
	"strings"
	"testing"
)

func TestGoLeanGobEncoderTypeString(t *testing.T) {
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
			result := descriptor.string()
			if result != name || descriptor.Name != name || descriptor.Id != id || len(idToTypeSlice) != before {
				t.Fatalf("registered=%t name %q: string got %q with descriptor %+v", registered, name, result, descriptor)
			}
			fmt.Fprint(&rows, id)
			for index := range len(name) {
				fmt.Fprint(&rows, " ", name[index])
			}
			fmt.Fprint(&rows, "|bytes")
			for index := range len(result) {
				fmt.Fprint(&rows, " ", result[index])
			}
			fmt.Fprintln(&rows)
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_GOB_GOB_ENCODER_TYPE_STRING"), []byte(rows.String()), 0o600); err != nil {
		t.Fatal(err)
	}
}
