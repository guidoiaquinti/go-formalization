package comment

import "testing"

func TestGoLeanLookupReview(t *testing.T) {
	link := &DocLink{ImportPath: "fmt", Name: "Print"}
	printer := &Printer{DocLinkBaseURL: "/pkg/"}
	if got := printer.docLinkURL(link); got != "/pkg/fmt/#Print" {
		t.Fatalf("default doc link = %q", got)
	}
	calls := 0
	printer.DocLinkURL = func(observed *DocLink) string {
		calls++
		if (calls == 1 && observed != nil) || (calls == 2 && observed != link) {
			t.Fatalf("unexpected callback argument %p on call %d", observed, calls)
		}
		if observed == nil {
			return "custom"
		}
		return ""
	}
	if first, second := printer.docLinkURL(nil), printer.docLinkURL(link); first != "custom" || second != "" || calls != 2 {
		t.Fatalf("custom doc link: got %q and %q with %d calls", first, second, calls)
	}
	for name, call := range map[string]func(){
		"nil printer":      func() { (*Printer)(nil).docLinkURL(link) },
		"nil default link": func() { (&Printer{}).docLinkURL(nil) },
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("%s unexpectedly returned", name)
				}
			}()
			call()
		}()
	}

	for _, name := range []string{"bufio", "math", "uuid", "weak"} {
		if !isStdPkg(name) {
			t.Errorf("isStdPkg(%q) = false", name)
		}
	}
	for _, name := range []string{"", "Math", "math/", "net/http", "weak\x00", "\xffmath"} {
		if isStdPkg(name) {
			t.Errorf("isStdPkg(%q) = true", name)
		}
	}
}
