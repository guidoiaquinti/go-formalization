namespace GoLean.Sync

/-- Go 1.27.0 sync/map.go:102–115. The list supplies the traversal order
of a map whose bindings remain stable. The trace includes the last call
when the callback stops or panics. -/
def mapRange (visit : α → Except ε Bool) : List α → List α × Except ε Unit
  | [] => ([], .ok ())
  | entry :: rest =>
    match visit entry with
    | .error problem => ([entry], .error problem)
    | .ok false => ([entry], .ok ())
    | .ok true =>
      let (visited, outcome) := mapRange visit rest
      (entry :: visited, outcome)

theorem mapRange_stop (visit : α → Except ε Bool) (entry : α) (rest : List α)
    (h : visit entry = .ok false) :
    mapRange visit (entry :: rest) = ([entry], .ok ()) := by
  simp [mapRange, h]

theorem mapRange_continue (entries : List α) :
    mapRange (fun _ => (.ok true : Except ε Bool)) entries = (entries, .ok ()) := by
  induction entries with
  | nil => rfl
  | cons entry rest ih => simp [mapRange, ih]

theorem mapRange_panic (visit : α → Except ε Bool) (entry : α) (rest : List α)
    (problem : ε) (h : visit entry = .error problem) :
    mapRange visit (entry :: rest) = ([entry], .error problem) := by
  simp [mapRange, h]

end GoLean.Sync
