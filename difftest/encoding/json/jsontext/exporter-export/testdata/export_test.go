package jsontext

import (
	"encoding/json/internal"
	"testing"
)

func TestGoLeanExporterExport(t *testing.T) {
	allowed := &internal.AllowInternalUse
	// Use an embedded zero-size value with backing storage of nonzero size.
	other := &struct {
		token internal.NotForPublicUse
		data  byte
	}{}
	if &other.token == allowed {
		t.Fatal("distinct pointer fixture aliases the internal token")
	}

	for _, tc := range []struct {
		name  string
		token *internal.NotForPublicUse
		panic any
	}{
		{"allowed", allowed, nil},
		{"nil", nil, "unauthorized call to Export"},
		{"distinct", &other.token, "unauthorized call to Export"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			defer func() {
				if got := recover(); got != tc.panic {
					t.Fatalf("panic = %v, want %v", got, tc.panic)
				}
			}()
			if got := Internal.Export(tc.token); got != (export{}) {
				t.Fatalf("Export returned %#v", got)
			}
		})
	}
}
