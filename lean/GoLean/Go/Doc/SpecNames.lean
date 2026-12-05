namespace GoLean.Go.Doc

inductive NameSpec (α : Type) where
  | value (names : List (Option α))
  | invalid

private def appendNames (names : List α) : List (Option α) → Except Unit (List α)
  | [] => .ok names
  | none :: _ => .error ()
  | some name :: rest => appendNames (names ++ [name]) rest

private def collectNames (names : List α) : List (NameSpec α) → Except Unit (List α)
  | [] => .ok names
  | .invalid :: _ => .error ()
  | .value identifiers :: rest => do
    let names ← appendNames names identifiers
    collectNames names rest

/-- Go 1.27.0, src/go/doc/reader.go:262–271. Traverse the specs and
identifiers in order. A failed assertion or nil pointer panics. -/
def specNames (specs : List (NameSpec α)) : Except Unit (List α) :=
  collectNames [] specs

private def nameLists : List (NameSpec α) → Option (List (List α))
  | [] => some []
  | .invalid :: _ => none
  | .value names :: rest => do
    let names ← names.mapM id
    let rest ← nameLists rest
    some (names :: rest)

private theorem appendNames_spec (prefixNames : List α) (ids : List (Option α)) :
    appendNames prefixNames ids =
      match ids.mapM id with
      | none => .error ()
      | some names => .ok (prefixNames ++ names) := by
  induction ids generalizing prefixNames with
  | nil => simp [appendNames, pure, Pure.pure]
  | cons id rest ih =>
    cases id with
    | none => rfl
    | some name =>
      rw [appendNames, ih, List.mapM_cons]
      cases rest.mapM id <;> simp [id, bind, Bind.bind, Option.bind, pure, Pure.pure, List.append_assoc]

private theorem collectNames_spec (prefixNames : List α) (specs : List (NameSpec α)) :
    collectNames prefixNames specs =
      match nameLists specs with
      | none => .error ()
      | some lists => .ok (prefixNames ++ lists.flatten) := by
  induction specs generalizing prefixNames with
  | nil => simp [collectNames, nameLists]
  | cons spec rest ih =>
    cases spec with
    | invalid => rfl
    | value ids =>
      simp only [collectNames, appendNames_spec, nameLists]
      cases ids.mapM id <;> simp [bind, Bind.bind, Option.bind, Except.bind]
      rename_i names
      rw [ih]
      cases nameLists rest <;>
        simp [List.append_assoc]

theorem specNames_spec (specs : List (NameSpec α)) :
    specNames specs =
      match nameLists specs with
      | none => .error ()
      | some lists => .ok lists.flatten := by
  simpa [specNames] using collectNames_spec [] specs

end GoLean.Go.Doc
