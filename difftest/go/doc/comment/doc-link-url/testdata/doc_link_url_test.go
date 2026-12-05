package comment

import (
	"bytes"
	"encoding/json"
	"os"
	"strings"
	"testing"
)

type docLinkURLFixture struct {
	Mode                   int
	HasLink                bool
	Base, Path, Recv, Name []byte
}

type docLinkURLOutcome struct {
	Calls    int
	Panicked bool
	URL      []byte
}

func observeDocLinkURL(t *testing.T, f docLinkURLFixture) (got docLinkURLOutcome) {
	t.Helper()
	var printer *Printer
	var link *DocLink
	if f.HasLink {
		link = &DocLink{
			Text:       []Text{Plain("display text")},
			ImportPath: string(f.Path), Recv: string(f.Recv), Name: string(f.Name),
		}
	}
	if f.Mode != 0 {
		printer = &Printer{DocLinkBaseURL: string(f.Base)}
		if f.Mode > 1 {
			printer.DocLinkURL = func(arg *DocLink) string {
				got.Calls++
				if arg != link {
					t.Fatalf("callback received a different link pointer")
				}
				if arg != nil && (arg.ImportPath != string(f.Path) || arg.Recv != string(f.Recv) ||
					arg.Name != string(f.Name) || len(arg.Text) != 1 || arg.Text[0] != Plain("display text")) {
					t.Fatalf("callback link fields changed")
				}
				switch f.Mode {
				case 2:
					return ""
				case 3:
					if arg == nil {
						return "N"
					}
					return strings.Join([]string{"L" + arg.ImportPath, arg.Recv, arg.Name}, "\x00")
				default:
					panic("callback panic")
				}
			}
		}
	}
	defer func() {
		if reason := recover(); reason != nil {
			if f.Mode == 4 && reason != "callback panic" {
				t.Fatalf("callback panic replaced by %v", reason)
			}
			got.Panicked = true
		}
	}()

	got.URL = []byte(printer.docLinkURL(link))
	return got
}

func TestGoLeanDocLinkURL(t *testing.T) {
	data, err := os.ReadFile(os.Getenv("GOLEAN_DOC_LINK_URL_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Fixture docLinkURLFixture
		Want    docLinkURLOutcome
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	for i, c := range cases {
		got := observeDocLinkURL(t, c.Fixture)
		if got.Calls != c.Want.Calls || got.Panicked != c.Want.Panicked || !bytes.Equal(got.URL, c.Want.URL) {
			t.Fatalf("case %d (%+v): Go = %+v, want %+v", i, c.Fixture, got, c.Want)
		}
	}
}
