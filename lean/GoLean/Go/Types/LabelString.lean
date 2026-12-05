import GoLean.Go.Types.ConstString

namespace GoLean.Go.Types.LabelString

open GoLean.Go.Types.ConstString (Scope qualifier)

structure Label where
  identity : Nat
  name : String
  scope : Option Scope
  storedType : Option String

/-- Go 1.27.0, go/types/object.go:520–641 and 652.
Label formatting shares the package-scope qualifier but suppresses
the stored type before constructing any type suffix. -/
def labelString : Option Label → Except Unit String
  | none => .error ()
  | some label =>
    .ok ("label " ++ qualifier ⟨label.identity, label.name, label.scope, none⟩ ++ label.name)

theorem nil_receiver : labelString none = .error () := rfl

theorem stored_type_ignored (id : Nat) (name : String) (scope : Option Scope)
    (first second : Option String) :
    labelString (some ⟨id, name, scope, first⟩) =
      labelString (some ⟨id, name, scope, second⟩) := rfl

theorem formatting (label : Label) :
    let renderedName := match label.scope with
      | none => label.name
      | some scope =>
        if scope.occupant = some label.identity ∧ scope.path ≠ "" then
          scope.path ++ "." ++ label.name
        else label.name
    labelString (some label) = .ok ("label " ++ renderedName) := by
  rcases label with ⟨identity, name, scope, storedType⟩
  cases scope <;> simp [labelString, qualifier, String.append_assoc]
  split <;> simp [*, String.append_assoc]

end GoLean.Go.Types.LabelString
