package constraint

import (
	"encoding/json"
	"os"
	"runtime"
	"testing"
)

func callGoLeanBinaryArg(helper func(Expr) string, expr Expr) (value string, raised any) {
	defer func() { raised = recover() }()
	return helper(expr), nil
}

func TestGoLeanBinaryArgs(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_OR_ARG_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	var cases []struct {
		Mode    int
		Tag     []byte
		WantOr  []byte
		WantAnd []byte
	}
	if err := json.NewDecoder(file).Decode(&cases); err != nil {
		t.Fatal(err)
	}
	for i, c := range cases {
		tag, other := &TagExpr{Tag: string(c.Tag)}, &TagExpr{Tag: "other"}
		operands := [...]Expr{
			tag, &NotExpr{X: tag}, &AndExpr{X: tag, Y: other}, &OrExpr{X: tag, Y: other},
			nil, (*TagExpr)(nil), (*NotExpr)(nil), (*AndExpr)(nil), (*OrExpr)(nil),
		}
		for _, profile := range []struct {
			name   string
			helper func(Expr) string
			want   []byte
		}{
			{"orArg", orArg, c.WantOr},
			{"andArg", andArg, c.WantAnd},
		} {
			got, raised := callGoLeanBinaryArg(profile.helper, operands[c.Mode])
			if c.Mode >= 4 {
				if _, ok := raised.(runtime.Error); !ok {
					t.Fatalf("%s row %d: expected runtime panic, got %v", profile.name, i, raised)
				}
			} else if raised != nil || got != string(profile.want) {
				t.Fatalf("%s row %d: got %q with panic %v, want %q", profile.name, i, got, raised, profile.want)
			}
		}
	}
}
