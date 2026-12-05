import GoLean.Reflect.TypePkgPath

namespace GoLean.Reflect.PkgPathFor

structure Descriptor where
  named : Bool
  metadata : Option String

/-- Go 1.27.0, src/reflect/type.go:710–723 and 756–758.
The ABI-to-rtype cast forwards a genuine descriptor unchanged.
A nil descriptor reaches the delegated field access and panics. -/
def pkgPathFor : Option Descriptor → Except Unit String
  | none => .error ()
  | some descriptor =>
    .ok (GoLean.Reflect.TypePkgPath.typePkgPath descriptor.named descriptor.metadata)

theorem pkgPathFor_nil : pkgPathFor none = .error () := rfl

theorem pkgPathFor_unnamed (metadata : Option String) :
    pkgPathFor (some ⟨false, metadata⟩) = .ok "" := rfl

theorem pkgPathFor_no_metadata :
    pkgPathFor (some ⟨true, none⟩) = .ok "" := rfl

theorem pkgPathFor_declared (path : String) :
    pkgPathFor (some ⟨true, some path⟩) = .ok path := rfl

end GoLean.Reflect.PkgPathFor
