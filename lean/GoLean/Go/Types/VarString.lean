import GoLean.Go.Types.ConstString

namespace GoLean.Go.Types.VarString

open GoLean.Go.Types.ConstString (Scope qualifier)

structure Variable where
  identity : Nat
  name : String
  scope : Option Scope
  typeText : Option String
  isField : Bool

/-- Go 1.27.0, go/types/object.go:520–641 and 650.
The field marker selects the prefix. Qualification depends on exact
package-scope membership, and type text is optional. -/
def varString : Option Variable → Except Unit String
  | none => .error ()
  | some object =>
    let kindText := if object.isField then "field " else "var "
    let packageQualifier := qualifier ⟨object.identity, object.name, object.scope, none⟩
    let suffix := object.typeText.map (fun text => " " ++ text) |>.getD ""
    .ok (kindText ++ packageQualifier ++ object.name ++ suffix)

theorem nil_receiver : varString none = .error () := rfl

theorem formatting (object : Variable) :
    let kindText := if object.isField then "field" else "var"
    let qualifiedName := match object.scope with
      | none => object.name
      | some scope =>
        if scope.occupant = some object.identity ∧ scope.path ≠ "" then
          scope.path ++ "." ++ object.name
        else object.name
    let body := match object.typeText with
      | none => qualifiedName
      | some text => qualifiedName ++ " " ++ text
    varString (some object) = .ok (kindText ++ " " ++ body) := by
  rcases object with ⟨identity, name, scope, text, isField⟩
  cases isField <;> cases scope <;> cases text <;>
    simp [varString, qualifier, String.append_assoc]
  all_goals split <;> simp [*, String.append_assoc]

end GoLean.Go.Types.VarString
