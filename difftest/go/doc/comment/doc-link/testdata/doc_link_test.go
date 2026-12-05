package comment

import (
	"encoding/json"
	"os"
	"testing"
)

type goleanDocLinkFixture struct {
	Text, Before, After     string
	PackageMode, SymbolMode int
}

type goleanDocLinkOutcome struct {
	Call, Key, Symbol        string
	Status, Path, Recv, Name string
}

func observeGoLeanDocLink(t *testing.T, f goleanDocLinkFixture) (out goleanDocLinkOutcome) {
	t.Helper()
	out.Call = "skip"
	calls := 0
	var parser *Parser
	if f.PackageMode >= 2 {
		parser = &Parser{}
		if f.PackageMode >= 3 {
			parser.LookupPackage = func(key string) (string, bool) {
				calls++
				out.Call, out.Key = "pkg", key
				switch f.PackageMode {
				case 4:
					return "example.org/doc", true
				case 5:
					return "", true
				case 6:
					panic("package callback")
				default:
					return "", false
				}
			}
		}
	}
	var d *parseDoc
	if f.PackageMode != 0 {
		d = &parseDoc{Parser: parser}
		if f.SymbolMode != 0 {
			d.lookupSym = func(recv, name string) bool {
				calls++
				out.Call, out.Key, out.Symbol = "sym", recv, name
				if f.SymbolMode == 3 {
					panic("symbol callback")
				}
				return f.SymbolMode == 2
			}
		}
	}
	defer func() {
		if recover() != nil {
			out.Status = "panic"
		}
		wantCalls := 1
		if out.Call == "skip" {
			wantCalls = 0
		}
		if calls != wantCalls {
			t.Fatalf("%+v: callback count %d, want %d", f, calls, wantCalls)
		}
	}()
	link, ok := d.docLink(f.Text, f.Before, f.After)
	if !ok {
		if link != nil {
			t.Fatalf("%+v: rejection returned %v", f, link)
		}
		out.Status = "miss"
		return out
	}
	if link == nil || link.Text != nil {
		t.Fatalf("%+v: expected a link whose text is still unset, got %#v", f, link)
	}
	out.Status, out.Path, out.Recv, out.Name = "ok", link.ImportPath, link.Recv, link.Name
	return out
}

func TestGoLeanDocCommentDocLink(t *testing.T) {
	var cases []struct {
		Fixture goleanDocLinkFixture
		Want    goleanDocLinkOutcome
	}
	data, err := os.ReadFile(os.Getenv("GOLEAN_DOC_COMMENT_DOC_LINK_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	for i, test := range cases {
		if got := observeGoLeanDocLink(t, test.Fixture); got != test.Want {
			t.Fatalf("case %d %+v: got %+v, want %+v", i, test.Fixture, got, test.Want)
		}
	}
	t.Logf("%d pinned docLink cases", len(cases))
}
