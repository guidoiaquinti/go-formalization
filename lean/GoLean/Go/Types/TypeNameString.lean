import GoLean.Go.Types.ConstString

namespace GoLean.Go.Types.TypeNameString

open GoLean.Go.Types.ConstString (Scope qualifier)

structure TypeText where
  basic : Bool
  parameter : Bool
  alias : Bool
  parameters : String
  body : String

structure TypeName where
  identity : Nat
  name : String
  scope : Option Scope
  typeText : Option TypeText
  universeAny : Bool

/-- Go 1.27.0, go/types/object.go:520–621 and 649.
Project delegated rendering for underlying types, alias right-hand
sides, bounds, and parameter lists. The wrapper decides which text
is included, how it is qualified, and when Universe any substitutes
the empty interface text. -/
def typeNameString : Option TypeName → Except Unit String
  | none => .error ()
  | some obj =>
    let nameText := qualifier ⟨obj.identity, obj.name, obj.scope, none⟩ ++ obj.name
    match obj.typeText with
    | none => .ok ("type " ++ nameText)
    | some typ =>
      let kindText := if typ.parameter then "type parameter " else "type "
      let head := kindText ++ nameText
      if typ.basic then .ok head else
        let assign := if typ.alias then " = " else " "
        let body := if obj.universeAny then "interface{}" else typ.body
        .ok (head ++ typ.parameters ++ assign ++ body)

theorem nil_receiver : typeNameString none = .error () := rfl

theorem absent_type (identity : Nat) (name : String) (scope : Option Scope) (any : Bool) :
    typeNameString (some ⟨identity, name, scope, none, any⟩) =
      .ok ("type " ++ qualifier ⟨identity, name, scope, none⟩ ++ name) := by
  simp [typeNameString, String.append_assoc]

theorem basic_discards_body (identity : Nat) (name parameters body : String)
    (scope : Option Scope) (alias any : Bool) :
    typeNameString (some ⟨identity, name, scope, some ⟨true, false, alias, parameters, body⟩, any⟩) =
      .ok ("type " ++ qualifier ⟨identity, name, scope, none⟩ ++ name) := by
  simp [typeNameString, String.append_assoc]

theorem rendered_type (identity : Nat) (name parameters body : String) (scope : Option Scope)
    (parameter alias any : Bool) :
    typeNameString (some ⟨identity, name, scope, some ⟨false, parameter, alias, parameters, body⟩, any⟩) =
      .ok ((if parameter then "type parameter" else "type") ++ " " ++
        (qualifier ⟨identity, name, scope, none⟩ ++ name) ++ parameters ++
        (if alias then " =" else "") ++ " " ++ (if any then "interface{}" else body)) := by
  cases parameter <;> cases alias <;> simp [typeNameString, String.append_assoc]

theorem scope_qualification (id : Nat) (name : String) (scope : Scope) (typ : Option TypeText)
    (any : Bool) :
    let qualifiedName :=
      if scope.occupant = some id ∧ scope.path ≠ "" then scope.path ++ "." ++ name else name
    typeNameString (some ⟨id, name, some scope, typ, any⟩) =
      typeNameString (some ⟨id, qualifiedName, none, typ, any⟩) := by
  by_cases qualified : scope.occupant = some id ∧ scope.path ≠ "" <;>
    cases typ <;> simp [typeNameString, qualifier, qualified, String.append_assoc]

end GoLean.Go.Types.TypeNameString
