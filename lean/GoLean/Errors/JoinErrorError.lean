namespace GoLean.Errors

/-- An interface slot is absent or holds a delegate with its fixture identity
and outcome. A missing outcome represents a delegate panic. -/
abbrev JoinErrorChild := Option (Nat × Option (List Nat))

private def appendJoined (bytes : List Nat) (calls : List Nat) :
    List JoinErrorChild → List Nat × Option (List Nat)
  | [] => (calls, some bytes)
  | none :: _ => (calls, none)
  | some (id, none) :: _ => (calls ++ [id], none)
  | some (id, some text) :: rest =>
    appendJoined (bytes ++ [10] ++ text) (calls ++ [id]) rest

/-- Go 1.27.0 src/errors/join.go:45–59. Start with the first Error
result and append a newline and projected delegated bytes for each later slot. -/
def joinErrorText : Option (List JoinErrorChild) → List Nat × Option (List Nat)
  | none | some [] | some (none :: _) => ([], none)
  | some (some (id, none) :: _) => ([id], none)
  | some (some (id, some text) :: rest) => appendJoined text [id] rest

private theorem appendJoined_success (entries : List (Nat × List Nat))
    (bytes calls : List Nat) :
    appendJoined bytes calls (entries.map fun (id, text) => some (id, some text)) =
      (calls ++ entries.map Prod.fst, some (bytes ++ (entries.flatMap fun p => 10 :: p.2))) := by
  induction entries generalizing bytes calls with
  | nil => simp [appendJoined]
  | cons p rest ih =>
    cases p with
    | mk id text => simp [appendJoined, ih, List.append_assoc]

theorem joinErrorText_success (id : Nat) (text : List Nat)
    (entries : List (Nat × List Nat)) :
    joinErrorText (some (some (id, some text) ::
      entries.map fun (id, text) => some (id, some text))) =
      (id :: entries.map Prod.fst, some (text ++ (entries.flatMap fun p => 10 :: p.2))) := by
  simp [joinErrorText, appendJoined_success]

theorem joinErrorText_nil : joinErrorText none = ([], none) := rfl
theorem joinErrorText_empty : joinErrorText (some []) = ([], none) := rfl

theorem joinErrorText_second_panics (first second : Nat) (text : List Nat)
    (rest : List JoinErrorChild) :
    joinErrorText (some (some (first, some text) :: some (second, none) :: rest)) =
      ([first, second], none) := rfl

/-- A failing slot is either a nil interface or a delegate that panics
after its invocation has been recorded. -/
private def failingSlot : Option Nat → JoinErrorChild
  | none => none
  | some id => some (id, none)

private theorem appendJoined_firstFailure (successful : List (Nat × List Nat))
    (bytes calls : List Nat) (failed : Option Nat) (rest : List JoinErrorChild) :
    appendJoined bytes calls
      ((successful.map fun (id, text) => some (id, some text)) ++ failingSlot failed :: rest) =
      (calls ++ successful.map Prod.fst ++ failed.toList, none) := by
  induction successful generalizing bytes calls with
  | nil => cases failed <;> simp [appendJoined, failingSlot]
  | cons entry successful ih =>
    obtain ⟨id, text⟩ := entry
    simp [appendJoined, ih, List.append_assoc]

/-- Every successful delegate preceding the first failing slot is called.
A panicking delegate is called as well, while a nil slot has no identity.
The unvisited suffix has no effect on the call trace or panic outcome. -/
theorem joinErrorText_firstFailure (successful : List (Nat × List Nat))
    (failed : Option Nat) (rest : List JoinErrorChild) :
    joinErrorText (some
      ((successful.map fun (id, text) => some (id, some text)) ++ failingSlot failed :: rest)) =
      (successful.map Prod.fst ++ failed.toList, none) := by
  cases successful with
  | nil => cases failed <;> rfl
  | cons entry successful =>
    obtain ⟨id, text⟩ := entry
    simp [joinErrorText, appendJoined_firstFailure]

end GoLean.Errors
