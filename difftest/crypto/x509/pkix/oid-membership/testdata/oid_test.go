package pkix

import (
	"encoding/asn1"
	"encoding/json"
	"io"
	"os"
	"testing"
)

func TestGoLeanOIDMembership(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_PKIX_OID_INPUTS"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	values := []any{nil, "attribute", map[string]int{"value": 1}, []int{1, 2}}
	dec := json.NewDecoder(file)
	count := 0
	for {
		var rows []struct {
			Query []int
			Types [][]int
			Want  bool
		}
		err := dec.Decode(&rows)
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		for _, row := range rows {
			var attrs []AttributeTypeAndValue
			if row.Types != nil {
				attrs = make([]AttributeTypeAndValue, len(row.Types))
			}
			for i, oid := range row.Types {
				attrs[i] = AttributeTypeAndValue{
					Type:  asn1.ObjectIdentifier(oid),
					Value: values[(count+i)%len(values)],
				}
			}
			if got := oidInAttributeTypeAndValue(asn1.ObjectIdentifier(row.Query), attrs); got != row.Want {
				t.Fatalf("row %d query %v types %v: Go %t, expected %t", count, row.Query, row.Types, got, row.Want)
			}
			count++
		}
	}
	if count != 60_599 {
		t.Fatalf("verified %d cases, expected 60599", count)
	}
	t.Logf("Go agreed with the membership specification in all %d cases", count)
}
