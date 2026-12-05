package types

import (
	"fmt"
	"go/token"
	"testing"
)

func TestGoLeanNewChecker(t *testing.T) {
	for confTag := range 3 {
		for fsetTag := range 2 {
			for pkgTag := range 3 {
				for infoTag := range 2 {
					t.Run(fmt.Sprintf("%d_%d_%d_%d", confTag, fsetTag, pkgTag, infoTag), func(t *testing.T) {
						var conf *Config
						if confTag != 0 {
							conf = &Config{GoVersion: "go1.27"}
							if confTag == 2 {
								conf.Context = NewContext()
							}
						}
						var fset *token.FileSet
						if fsetTag != 0 {
							fset = token.NewFileSet()
						}
						var pkg *Package
						switch pkgTag {
						case 1:
							pkg = NewPackage("example.test/pkg", "fixture")
							pkg.goVersion = "go1.25"
						case 2:
							pkg = Unsafe
						}
						var version string
						if pkg != nil {
							version = pkg.goVersion
						}
						var info *Info
						if infoTag != 0 {
							info = &Info{}
						}

						checker := NewChecker(conf, fset, pkg, info)
						second := NewChecker(conf, fset, pkg, info)
						if checker == nil || checker == second || checker.conf == nil || checker.Info == nil {
							t.Fatal("expected distinct initialized checker instances")
						}
						if conf != nil && (checker.conf != conf || checker.ctxt != conf.Context) ||
							conf == nil && (checker.conf == second.conf || checker.ctxt != nil) {
							t.Fatal("configuration or context mismatch")
						}
						if info != nil && checker.Info != info || info == nil && checker.Info == second.Info {
							t.Fatal("Info default or identity mismatch")
						}
						if checker.fset != fset || checker.pkg != pkg || pkg != nil && pkg.goVersion != version {
							t.Fatal("file set or package changed")
						}
						if checker.objMap == nil || len(checker.objMap) != 0 ||
							checker.impMap == nil || len(checker.impMap) != 0 ||
							checker.usedVars == nil || len(checker.usedVars) != 0 ||
							checker.usedPkgNames == nil || len(checker.usedPkgNames) != 0 {
							t.Fatal("expected four allocated empty maps")
						}
						checker.objMap[nil] = nil
						checker.impMap[importKey{}] = nil
						checker.usedVars[nil] = true
						checker.usedPkgNames[nil] = true
						if len(second.objMap) != 0 || len(second.impMap) != 0 ||
							len(second.usedVars) != 0 || len(second.usedPkgNames) != 0 {
							t.Fatal("checkers share constructor maps")
						}
					})
				}
			}
		}
	}
}
