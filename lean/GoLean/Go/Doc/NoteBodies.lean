import Init.Data.List.Lemmas

namespace GoLean.Go.Doc

private def appendNoteBodies : List (List Nat) → List (Option (List Nat)) →
    Except Unit (List (List Nat))
  | acc, [] => .ok acc
  | _, none :: _ => .error ()
  | acc, some body :: rest => appendNoteBodies (acc ++ [body]) rest

/-- Go 1.27.0, src/go/doc/reader.go:917–923. Model Note pointers as optional
raw Body bytes, and preserve the nil output of the empty append loop. -/
def noteBodies (notes : Option (List (Option (List Nat)))) :
    Except Unit (Option (List (List Nat))) := do
  let bodies ← appendNoteBodies [] (notes.getD [])
  return if bodies.isEmpty then none else some bodies

private theorem appendNoteBodies_spec (notes : List (Option (List Nat))) (acc : List (List Nat)) :
    appendNoteBodies acc notes =
      if notes.all Option.isSome then .ok (acc ++ notes.filterMap id) else .error () := by
  induction notes generalizing acc with
  | nil => simp [appendNoteBodies]
  | cons note rest ih =>
    cases note with
    | none => rfl
    | some body =>
      cases complete : rest.all Option.isSome <;>
        simp [appendNoteBodies, ih, complete, List.append_assoc]

theorem noteBodies_spec (notes : Option (List (Option (List Nat)))) :
    let entries := notes.getD []
    noteBodies notes =
      if entries.all Option.isSome then
        if entries.isEmpty then .ok none else .ok (some (entries.filterMap id))
      else .error () := by
  rcases notes with _ | entries
  · rfl
  · rcases entries with _ | ⟨entry, rest⟩
    · rfl
    · cases entry with
      | none => rfl
      | some head =>
        cases complete : rest.all Option.isSome <;>
          simp [noteBodies, appendNoteBodies_spec, complete] <;> rfl

end GoLean.Go.Doc
