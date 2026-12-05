namespace GoLean.Reflect.TypePkgPath

/-- Go 1.27.0, src/reflect/type.go:710–719. An unnamed type has no
package path. For a named type, the path is obtained from its
optional uncommon metadata, independently of its display name. -/
def typePkgPath (named : Bool) (metadata : Option String) : String :=
  if named then metadata.getD "" else ""

theorem typePkgPath_unnamed (metadata : Option String) :
    typePkgPath false metadata = "" := rfl

theorem typePkgPath_no_metadata :
    typePkgPath true none = "" := rfl

theorem typePkgPath_declared (path : String) :
    typePkgPath true (some path) = path := rfl

end GoLean.Reflect.TypePkgPath
