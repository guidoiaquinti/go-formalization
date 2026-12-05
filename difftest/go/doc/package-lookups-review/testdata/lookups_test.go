package doc

import "testing"

func TestGoLeanPackageLookupsReview(t *testing.T) {
	pkg := Package{
		Name:         "self",
		importByName: map[string]string{"self": "", "alias": "example.org/imported"},
		syms:         map[string]bool{"T.M": true, "T.N": false, "TM": false, "M": false, "Top": true},
	}
	for _, probe := range []struct {
		name, path string
		ok         bool
	}{
		{"self", "", false},
		{"alias", "example.org/imported", true},
		{"missing", "", false},
	} {
		if path, ok := pkg.lookupPackage(probe.name); path != probe.path || ok != probe.ok {
			t.Fatalf("lookupPackage(%q) = (%q, %t), want (%q, %t)", probe.name, path, ok, probe.path, probe.ok)
		}
	}
	pkg.importByName["self"] = "example.org/shadow"
	if path, ok := pkg.lookupPackage("self"); path != "example.org/shadow" || !ok {
		t.Fatalf("same-name import did not shadow the package: (%q, %t)", path, ok)
	}
	delete(pkg.importByName, "self")
	if path, ok := pkg.lookupPackage("self"); path != "" || !ok {
		t.Fatalf("absent import did not fall back to the package: (%q, %t)", path, ok)
	}
	if !pkg.lookupSym("T", "M") || pkg.lookupSym("T", "N") || pkg.lookupSym("", "M") ||
		!pkg.lookupSym("", "Top") || pkg.lookupSym("", "Missing") {
		t.Fatal("lookupSym did not distinguish qualified keys, top-level keys, false entries and misses")
	}
	var absent *Package
	for name, call := range map[string]func(){
		"lookupPackage": func() { absent.lookupPackage("self") },
		"lookupSym":     func() { absent.lookupSym("T", "M") },
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("%s unexpectedly returned on a nil receiver", name)
				}
			}()
			call()
		}()
	}
}
