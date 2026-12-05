namespace GoLean.Reflect.TypeIns

inductive Descriptor where
  | function (inputs : List Nat)
  | other (name : String)

private def visit : List Bool → List Nat → List Nat
  | _, [] => []
  | [], inputs => inputs
  | keepGoing :: decisions, input :: rest =>
    input :: (if keepGoing then visit decisions rest else [])

/-- Each traversal starts at the first input with its own callback
decisions. After a script runs out, further callbacks return true. -/
def typeIns (descriptor : Descriptor) (scripts : List (List Bool)) :
    Except String (List (List Nat)) :=
  match descriptor with
  | .function inputs => .ok (scripts.map fun decisions => visit decisions inputs)
  | .other name => .error ("reflect: Ins of non-func type " ++ name)

private def expectedPrefix (decisions : List Bool) (inputs : List Nat) : List Nat :=
  let leading := (decisions.takeWhile id).length
  if leading = decisions.length then inputs else inputs.take (leading + 1)

private theorem visit_prefix (decisions : List Bool) (inputs : List Nat) :
    visit decisions inputs = expectedPrefix decisions inputs := by
  induction decisions generalizing inputs with
  | nil => cases inputs <;> rfl
  | cons decision decisions ih =>
    cases inputs with
    | nil => simp [visit, expectedPrefix]
    | cons input rest =>
      cases decision <;> simp [visit, expectedPrefix, ih, List.take_succ_cons]
      split <;> simp_all

theorem typeIns_restart (inputs : List Nat) (scripts : List (List Bool)) :
    typeIns (.function inputs) scripts =
      .ok (scripts.map fun decisions => expectedPrefix decisions inputs) := by
  simp [typeIns, visit_prefix]

theorem typeIns_eager_panic (name : String) (scripts : List (List Bool)) :
    typeIns (.other name) scripts = .error ("reflect: Ins of non-func type " ++ name) := rfl

end GoLean.Reflect.TypeIns
