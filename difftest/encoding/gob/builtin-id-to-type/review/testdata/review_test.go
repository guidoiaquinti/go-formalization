package gob

import (
	"fmt"
	"math"
	"os"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanReviewBuiltinIdToType(t *testing.T) {
	var rows strings.Builder
	identities := make(map[gobType]int)
	fields := make([]string, len(builtinIdToTypeSlice))
	for i, value := range builtinIdToTypeSlice {
		token := -1
		if value != nil {
			var exists bool
			if token, exists = identities[value]; !exists {
				token = 1000 - 3*i
				identities[value] = token
			}
		}
		fields[i] = strconv.Itoa(token)
	}
	fmt.Fprintln(&rows, strings.Join(fields, " "))
	lookup := func(id typeId, want gobType) {
		t.Helper()
		if got := builtinIdToType(id); got != want {
			t.Fatalf("builtin ID %d returned %v (%T), want %v (%T)", id, got, got, want, want)
		}
		token := -1
		if want != nil {
			var exists bool
			if token, exists = identities[want]; !exists {
				t.Fatalf("descriptor %v missing from projected snapshot", want)
			}
		}
		fmt.Fprintf(&rows, "%d|%d\n", id, token)
	}
	lookup(0, nil)
	lookup(1, tBool.gobType())
	lookup(6, tString.gobType())
	lookup(16, tWireType.gobType())
	lookup(23, mustGetTypeInfo(reflect.TypeFor[mapType]()).id.gobType())
	for _, id := range []typeId{math.MinInt32, -1, 63, 64, math.MaxInt32} {
		lookup(id, nil)
	}

	// Creating ordinary local type metadata grows the live type table.
	// The separate builtin table must not return that new descriptor.
	type reviewerRecord struct{ Count int }
	newID := mustGetTypeInfo(reflect.TypeFor[reviewerRecord]()).id
	if newID < firstUserId || idToType(newID) == nil {
		t.Fatalf("fixture failed to register a live user type at ID %d", newID)
	}
	lookup(newID, nil)
	lookup(1, tBool.gobType())
	if err := os.WriteFile(os.Getenv("GOLEAN_GOB_REVIEW_BUILTIN_ID_ROWS"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
