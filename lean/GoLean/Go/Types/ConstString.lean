namespace GoLean.Go.Types.ConstString

structure Scope where
  path : String
  occupant : Option Nat

structure Constant where
  identity : Nat
  name : String
  scope : Option Scope
  typeText : Option String

def qualifier (constant : Constant) : String :=
  match constant.scope with
  | none => ""
  | some scope =>
    if scope.occupant == some constant.identity && scope.path != "" then scope.path ++ "."
    else ""

/-- Go 1.27.0, go/types/object.go:520–641 and 648.
Project the delegated type rendering. The exact declaration pointer
must occupy its package-scope name for qualification. -/
def constString : Option Constant → Except Unit String
  | none => .error ()
  | some constant =>
    let suffix := constant.typeText.map (fun text => " " ++ text) |>.getD ""
    .ok ("const " ++ qualifier constant ++ constant.name ++ suffix)

theorem nil_receiver : constString none = .error () := rfl

theorem nil_type_without_scope (id : Nat) (name : String) :
    constString (some ⟨id, name, none, none⟩) = .ok ("const " ++ name) := by
  simp [constString, qualifier]

theorem typed_without_scope (id : Nat) (name text : String) :
    constString (some ⟨id, name, none, some text⟩) = .ok ("const " ++ name ++ " " ++ text) := by
  simp [constString, qualifier, String.append_assoc]

theorem own_scope_qualified (id : Nat) (name path text : String) (nonempty : path ≠ "") :
    constString (some ⟨id, name, some ⟨path, some id⟩, some text⟩) =
      .ok ("const " ++ path ++ "." ++ name ++ " " ++ text) := by
  simp [constString, qualifier, nonempty, String.append_assoc]

theorem other_scope_unqualified (id : Nat) (occupant : Option Nat) (name path : String)
    (typeText : Option String) (different : occupant ≠ some id) :
    constString (some ⟨id, name, some ⟨path, occupant⟩, typeText⟩) =
      .ok ("const " ++ name ++ (match typeText with | none => "" | some text => " " ++ text)) := by
  cases typeText <;> simp [constString, qualifier, different]

theorem empty_path_unqualified (id : Nat) (name text : String) :
    constString (some ⟨id, name, some ⟨"", some id⟩, some text⟩) =
      .ok ("const " ++ name ++ " " ++ text) := by
  simp [constString, qualifier, String.append_assoc]

theorem missing_type_omits_suffix (id : Nat) (name path : String) (nonempty : path ≠ "") :
    constString (some ⟨id, name, some ⟨path, some id⟩, none⟩) =
      .ok ("const " ++ path ++ "." ++ name) := by
  simp [constString, qualifier, nonempty, String.append_assoc]

theorem formatting (constant : Constant) :
    let qualifiedName :=
      match constant.scope with
      | none => constant.name
      | some scope =>
        if scope.occupant = some constant.identity ∧ scope.path ≠ "" then
          scope.path ++ "." ++ constant.name
        else constant.name
    let body := match constant.typeText with
      | none => qualifiedName
      | some text => qualifiedName ++ " " ++ text
    constString (some constant) = .ok ("const " ++ body) := by
  rcases constant with ⟨identity, name, scope, typeText⟩
  cases scope <;> cases typeText <;> simp [constString, qualifier, String.append_assoc]
  all_goals split <;> simp [*, String.append_assoc]

end GoLean.Go.Types.ConstString
