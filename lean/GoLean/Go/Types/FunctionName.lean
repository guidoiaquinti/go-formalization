import GoLean.Go.Types.PackageFormat

namespace GoLean.Go.Types.FunctionName

open PackageFormat (Package packagePrefix)

inductive Receiver where
  | absent
  | interfaceType
  | rendered (text : String) (qualifierCalls : Nat)

inductive Signature where
  | absent
  | regular (receiver : Receiver)
  | wrongType

structure WriteResult where
  text : String
  calls : Nat
  panicked : Bool
  deriving DecidableEq

/-- Go 1.27.0 src/go/types/object.go:656–677. The ordinary receiver's
    WriteType result and its qualifier calls are parameters of the composition. -/
def writeFuncName (initial name : String) (pkg : Option Package)
    (qualifierText : Option String) (signature : Signature) : WriteResult :=
  match signature with
  | .wrongType => ⟨initial, 0, true⟩
  | .absent => ⟨initial ++ name, 0, false⟩
  | .regular .absent =>
    let (qualifierPrefix, calls) := packagePrefix pkg qualifierText
    ⟨initial ++ qualifierPrefix ++ name, calls, false⟩
  | .regular .interfaceType => ⟨initial ++ "(interface)." ++ name, 0, false⟩
  | .regular (.rendered text calls) => ⟨initial ++ "(" ++ text ++ ")." ++ name, calls, false⟩

/-- Go 1.27.0 src/go/types/object.go:440–444. Uses an empty buffer
    and the default qualifier. -/
def fullName (name : String) (pkg : Option Package) (signature : Signature) : WriteResult :=
  writeFuncName "" name pkg none signature

theorem writeFuncName_interface (initial name : String) (pkg : Option Package) (q : Option String) :
    writeFuncName initial name pkg q (.regular .interfaceType) =
      ⟨initial ++ "(interface)." ++ name, 0, false⟩ := rfl

theorem writeFuncName_missing (initial name : String) (pkg : Option Package) (q : Option String) :
    writeFuncName initial name pkg q .absent = ⟨initial ++ name, 0, false⟩ := rfl

theorem fullName_package :
    fullName "f" (some ⟨"local", "domain/pkg", []⟩) (.regular .absent) =
      ⟨"domain/pkg.f", 0, false⟩ := rfl

end GoLean.Go.Types.FunctionName
