import GoLean.Go.Types.FunctionName

namespace GoLean.Go.Types.FuncString

open GoLean.Go.Types.FunctionName (Receiver writeFuncName)
open GoLean.Go.Types.PackageFormat (Package packagePrefix)

structure Function where
  name : String
  pkg : Option Package
  signature : Option (Receiver × String)

/-- Go 1.27.0, go/types/object.go:549–555 and 651–677.
Use the default qualifier and append the signature text only when
the underlying declaration contains a signature. -/
def funcString : Option Function → Except Unit String
  | none => .error ()
  | some f =>
    match f.signature with
    | none => .ok (writeFuncName "func " f.name f.pkg none .absent).text
    | some (receiver, signature) =>
      .ok ((writeFuncName "func " f.name f.pkg none (.regular receiver)).text ++ signature)

theorem nil_receiver : funcString none = .error () := rfl

theorem absent_signature (name : String) (pkg : Option Package) :
    funcString (some ⟨name, pkg, none⟩) = .ok ("func " ++ name) := rfl

theorem package_function (name signature : String) (pkg : Option Package) :
    let qualifiedName := match pkg with
      | none => name
      | some p => if p.path = "" then name else p.path ++ "." ++ name
    funcString (some ⟨name, pkg, some (.absent, signature)⟩) =
      .ok ("func " ++ qualifiedName ++ signature) := by
  cases pkg <;> simp [funcString, writeFuncName, packagePrefix, String.append_assoc]
  split <;> simp [*, String.append_assoc]

theorem interface_method (name signature : String) (pkg : Option Package) :
    funcString (some ⟨name, pkg, some (.interfaceType, signature)⟩) =
      .ok ("func (interface)." ++ name ++ signature) := rfl

theorem other_method (name receiver signature : String) (calls : Nat) (pkg : Option Package) :
    funcString (some ⟨name, pkg, some (.rendered receiver calls, signature)⟩) =
      .ok ("func (" ++ receiver ++ ")." ++ name ++ signature) := by
  simp [funcString, writeFuncName, String.append_assoc]

end GoLean.Go.Types.FuncString
