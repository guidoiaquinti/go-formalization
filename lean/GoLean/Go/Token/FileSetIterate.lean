namespace GoLean.Go.Token

inductive IterAction where
  | keep
  | removeCurrent
  | append (file : Nat)

private def visit (state : List Nat) : List Nat → List (Bool × IterAction) →
    List Nat × List Nat
  | _, [] => ([], state)
  | [], _ => ([], state)
  | file :: rest, (continues, action) :: plan =>
    let (state, rest) := match action with
      | .keep => (state, rest)
      | .removeCurrent => (state.filter (· != file), rest)
      | .append fresh => (state ++ [fresh], rest ++ [fresh])
    if continues then
      let (visited, final) := visit state rest plan
      (file :: visited, final)
    else ([file], state)
termination_by _ plan => plan.length

/-- Go 1.27.0 src/go/token/position.go:541–554 and tree.go:131–151.
The input order represents the tree's order, with callbacks allowed to
remove the current file or append a new highest-base file. -/
def fileSetIterate (files : List Nat) (plan : List (Bool × IterAction)) :
    List Nat × List Nat :=
  visit files files plan

theorem fileSetIterate_empty (plan : List (Bool × IterAction)) :
    fileSetIterate [] plan = ([], []) := by
  cases plan <;> simp [fileSetIterate, visit]

theorem fileSetIterate_stops (file : Nat) (rest : List Nat) (plan : List (Bool × IterAction)) :
    fileSetIterate (file :: rest) ((false, .keep) :: plan) = ([file], file :: rest) := by
  simp [fileSetIterate, visit]

end GoLean.Go.Token
