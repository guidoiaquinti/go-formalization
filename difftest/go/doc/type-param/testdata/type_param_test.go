package doc

import (
	"encoding/json"
	"go/ast"
	"os"
	"testing"
)

func TestGoLeanLookupTypeParam(t *testing.T) {
	data, err := os.ReadFile(os.Getenv("GOLEAN_DOC_TYPE_PARAM_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Name   []byte
		Fields []*[]*[]byte
		Want   int
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	for i, fixture := range cases {
		var fields *ast.FieldList
		identities := map[*ast.Ident]int{}
		if fixture.Fields != nil {
			fields = &ast.FieldList{List: make([]*ast.Field, len(fixture.Fields))}
			for j, field := range fixture.Fields {
				if field == nil {
					continue
				}
				names := make([]*ast.Ident, len(*field))
				for k, id := range *field {
					if id != nil {
						names[k] = ast.NewIdent(string(*id))
						identities[names[k]] = len(identities)
					}
				}
				fields.List[j] = &ast.Field{Names: names}
			}
		}
		got := func() (result int) {
			defer func() {
				if recover() != nil {
					result = -2
				}
			}()
			id := lookupTypeParam(string(fixture.Name), fields)
			if id == nil {
				return -1
			}
			if identity, ok := identities[id]; ok {
				return identity
			}
			return -3
		}()
		if got != fixture.Want {
			t.Fatalf("case %d: got %d, want %d", i, got, fixture.Want)
		}
	}
}
