namespace GoLean.Reflect.TypeMethods

private def visit : List Bool → List Nat → List Nat
  | _, [] => []
  | [], methods => methods
  | keepGoing :: decisions, method :: rest =>
    method :: (if keepGoing then visit decisions rest else [])

/-- Go 1.27.0, src/reflect/type.go:957–965. The delegate supplies
the ordered Method descriptors. Each traversal starts at index zero. -/
def typeMethods (methods : List Nat) (scripts : List (List Bool)) : List (List Nat) :=
  scripts.map fun decisions => visit decisions methods

private def expectedPrefix (decisions : List Bool) (methods : List Nat) : List Nat :=
  let leading := (decisions.takeWhile id).length
  if leading = decisions.length then methods else methods.take (leading + 1)

private theorem visit_prefix (decisions : List Bool) (methods : List Nat) :
    visit decisions methods = expectedPrefix decisions methods := by
  induction decisions generalizing methods with
  | nil => cases methods <;> rfl
  | cons decision decisions ih =>
    cases methods with
    | nil => simp [visit, expectedPrefix]
    | cons method rest =>
      cases decision <;> simp [visit, expectedPrefix, ih, List.take_succ_cons]
      split <;> simp_all

theorem typeMethods_restart (methods : List Nat) (scripts : List (List Bool)) :
    typeMethods methods scripts = scripts.map (fun decisions => expectedPrefix decisions methods) := by
  simp [typeMethods, visit_prefix]

end GoLean.Reflect.TypeMethods
