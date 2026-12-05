package doc

import (
	"encoding/json"
	"go/ast"
	"os"
	"testing"
)

type recvStringParam struct {
	Kind string
	Name []byte
}

type recvStringNode struct {
	Kind string
	Name []byte
	Args []recvStringParam
}

func recvStringFixture(t *testing.T, nodes []recvStringNode) ast.Expr {
	t.Helper()
	var value ast.Expr
	for _, n := range nodes {
		var args []ast.Expr
		for i, arg := range n.Args {
			switch arg.Kind {
			case "id":
				args = append(args, &ast.Ident{Name: string(arg.Name)})
			case "nilid":
				args = append(args, (*ast.Ident)(nil))
			case "other":
				if i%2 == 0 {
					args = append(args, &ast.ParenExpr{X: ast.NewIdent("Z")})
				} else {
					args = append(args, nil)
				}
			default:
				t.Fatalf("unknown parameter fixture %q", arg.Kind)
			}
		}
		switch n.Kind {
		case "id":
			value = &ast.Ident{Name: string(n.Name)}
		case "nilid":
			value = (*ast.Ident)(nil)
		case "nilstar":
			value = (*ast.StarExpr)(nil)
		case "nilindex":
			value = (*ast.IndexExpr)(nil)
		case "nillist":
			value = (*ast.IndexListExpr)(nil)
		case "other":
			value = nil
		case "paren":
			value = &ast.ParenExpr{X: ast.NewIdent("T")}
		case "star":
			value = &ast.StarExpr{X: value}
		case "index":
			value = &ast.IndexExpr{X: value, Index: args[0]}
		case "list":
			value = &ast.IndexListExpr{X: value, Indices: args}
		default:
			t.Fatalf("unknown expression fixture %q", n.Kind)
		}
	}
	return value
}

func observeGoLeanRecvString(input ast.Expr) (result string, panicked bool) {
	defer func() { panicked = recover() != nil }()
	return recvString(input), false
}

func TestGoLeanDocRecvString(t *testing.T) {
	var cases []struct {
		Nodes []recvStringNode
		Panic bool
		Want  []byte
	}
	data, err := os.ReadFile(os.Getenv("GOLEAN_DOC_RECV_STRING_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	for i, test := range cases {
		input := recvStringFixture(t, test.Nodes)
		got, panicked := observeGoLeanRecvString(input)
		if panicked != test.Panic || (!panicked && got != string(test.Want)) {
			t.Fatalf("case %d (%+v): got %q with panic %t, want %q with panic %t",
				i, test.Nodes, got, panicked, test.Want, test.Panic)
		}
	}
	t.Logf("%d pinned recvString cases", len(cases))
}
