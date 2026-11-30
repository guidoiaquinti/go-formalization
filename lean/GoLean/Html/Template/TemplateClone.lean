namespace GoLean.Html.Template

/-- Go 1.27.0 html/template/template.go:247–283. The text clone enumerates
names and trees, and each source association must still be cloneable. The
output list represents a fresh namespace with independently copied trees. -/
def templateClone (root : String) (escaped : Bool) (blocked : String → ε)
    (cloneText : Unit → Except ε (List (String × τ)))
    (canCopy : String → Bool) (copy : τ → τ) : Except ε (String × List (String × τ)) := do
  if escaped then throw (blocked root)
  let originals ← cloneText ()
  let copies ← originals.mapM fun (name, tree) =>
    if canCopy name then pure (name, copy tree) else throw (blocked root)
  return (root, copies)

theorem templateClone_escaped (root : String) (blocked : String → ε)
    (cloneText : Unit → Except ε (List (String × τ)))
    (canCopy : String → Bool) (copy : τ → τ) :
    templateClone root true blocked cloneText canCopy copy = .error (blocked root) := rfl

theorem templateClone_blockedAssociation (root name : String) (blocked : String → ε)
    (canCopy : String → Bool) (copy : τ → τ) (tree : τ) (rest : List (String × τ))
    (unavailable : canCopy name = false) :
    templateClone root false blocked (fun _ => .ok ((name, tree) :: rest)) canCopy copy =
      .error (blocked root) := by
  simp [templateClone, List.mapM_cons, unavailable, Bind.bind, Except.bind, Pure.pure, Except.pure] <;> rfl

theorem templateClone_copiesPair (root child : String) (blocked : String → ε)
    (copy : τ → τ) (a b : τ) :
    templateClone root false blocked (fun _ => .ok [(root, a), (child, b)]) (fun _ => true) copy =
      .ok (root, [(root, copy a), (child, copy b)]) := rfl

end GoLean.Html.Template
