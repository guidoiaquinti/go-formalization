import GoLean.Go.Doc.ReadNote

namespace GoLean.Go.Doc

structure NoteComment where
  raw : List Nat
  pos : Int
  endPos : Int

abbrev NoteGroup := Option (List (Option NoteComment))
abbrev NotesMap := Option (List Nat → List ReadNoteEntry)
abbrev NoteProjection :=
  List NoteComment → Except Unit (List Nat × Option (Int × Int))

structure ReadNotesResult where
  panicked : Bool
  notes : NotesMap

private def commentStartsNote (comment : NoteComment) : Bool :=
  match comment.raw with
  | 47 :: 47 :: rest | 47 :: 42 :: rest => (noteMarkerMatch rest).isSome
  | _ => false

private inductive NoteRead where
  | segment (comments : List NoteComment)
  | invalid

private def flushNote (pending : List NoteComment) : List NoteRead :=
  if pending.isEmpty then [] else [.segment pending.reverse]

private def groupReads : List (Option NoteComment) → List NoteComment → List NoteRead
  | [], pending => flushNote pending
  | none :: _, _ => [.invalid]
  | some comment :: rest, pending =>
    if commentStartsNote comment then flushNote pending ++ groupReads rest [comment]
    else groupReads rest (if pending.isEmpty then [] else comment :: pending)

private def noteReads (group : NoteGroup) : List NoteRead :=
  group.elim [.invalid] (fun group => groupReads group [])

private def applyNote (receiver : Bool) (project : NoteProjection) (state : ReadNotesResult) :
    NoteRead → ReadNotesResult
  | .invalid => {state with panicked := true}
  | .segment comments =>
    match readNote receiver (project comments) state.notes with
    | .error () => {state with panicked := true}
    | .ok none => state
    | .ok (some (marker, entries)) =>
      {state with notes := state.notes.map (fun old key => if key == marker then entries else old key)}

private def runReads (receiver : Bool) (project : NoteProjection) :
    List NoteRead → ReadNotesResult → ReadNotesResult
  | [], state => state
  | read :: rest, state =>
    if state.panicked then state else runReads receiver project rest (applyNote receiver project state read)

/-- Go 1.27.0, src/go/doc/reader.go:543–559. Raw comment bytes determine
    note boundaries. A projected CommentGroup.Text and source span are
    supplied for each segment, as in readNote. Earlier updates survive
    a failed read; a nil comment aborts without flushing a pending note. -/
def readNotes (receiver : Bool) (project : NoteProjection) (groups : List NoteGroup)
    (notes : NotesMap) : ReadNotesResult :=
  runReads receiver project (groups.flatMap noteReads) ⟨false, notes⟩

private theorem runReads_panicked (receiver : Bool) (project : NoteProjection)
    (reads : List NoteRead) (state : ReadNotesResult) (failed : state.panicked = true) :
    runReads receiver project reads state = state := by
  cases reads <;> simp [runReads, failed]

private theorem runReads_append (receiver : Bool) (project : NoteProjection)
    (left right : List NoteRead) (state : ReadNotesResult) :
    runReads receiver project (left ++ right) state =
      runReads receiver project right (runReads receiver project left state) := by
  induction left generalizing state with
  | nil => rfl
  | cons read rest ih =>
    cases h : state.panicked <;>
      simp [runReads, h, ih, runReads_panicked receiver project right state]

/-- Groups are processed independently. A later group receives the
    earlier notes only if execution has not panicked. -/
theorem readNotes_appendGroups (receiver : Bool) (project : NoteProjection)
    (left right : List NoteGroup) (notes : NotesMap) :
    readNotes receiver project (left ++ right) notes =
      let earlier := readNotes receiver project left notes
      if earlier.panicked then earlier else readNotes receiver project right earlier.notes := by
  have resume (state : ReadNotesResult) :
      runReads receiver project (right.flatMap noteReads) state =
        if state.panicked then state
        else runReads receiver project (right.flatMap noteReads) ⟨false, state.notes⟩ := by
    rcases state with ⟨failed, notes⟩
    cases failed <;> simp [runReads_panicked]
  simp only [readNotes, List.flatMap_append, runReads_append]
  exact resume _

private theorem groupReads_continuations (tail : List NoteComment)
    (plain : ∀ comment ∈ tail, commentStartsNote comment = false)
    (recent : NoteComment) (older : List NoteComment) :
    groupReads (tail.map some) (recent :: older) = [.segment ((recent :: older).reverse ++ tail)] := by
  induction tail generalizing recent older with
  | nil => simp [groupReads, flushNote]
  | cons first rest ih =>
    have firstPlain := plain first (by simp)
    have restPlain : ∀ comment ∈ rest, commentStartsNote comment = false :=
      fun comment member => plain comment (by simp [member])
    simp [groupReads, firstPlain, ih restPlain, List.append_assoc]

/-- A marker followed only by valid continuation comments yields a
    single delegated read, with the original comments in order. -/
theorem readNotes_singleSegment (receiver : Bool) (project : NoteProjection)
    (first : NoteComment) (tail : List NoteComment) (notes : NotesMap)
    (starts : commentStartsNote first = true)
    (plain : ∀ comment ∈ tail, commentStartsNote comment = false) :
    readNotes receiver project [some (some first :: tail.map some)] notes =
      applyNote receiver project ⟨false, notes⟩ (.segment (first :: tail)) := by
  simp [readNotes, noteReads, groupReads, starts, flushNote, groupReads_continuations tail plain first [],
    runReads]

/-- The second marker flushes the first segment before it starts a
    separate read with its own continuations. -/
theorem readNotes_adjacentMarkers (receiver : Bool) (project : NoteProjection)
    (first second : NoteComment) (tail : List NoteComment) (notes : NotesMap)
    (startsFirst : commentStartsNote first = true)
    (startsSecond : commentStartsNote second = true)
    (plain : ∀ comment ∈ tail, commentStartsNote comment = false) :
    readNotes receiver project [some (some first :: some second :: tail.map some)] notes =
      let earlier := applyNote receiver project ⟨false, notes⟩ (.segment [first])
      if earlier.panicked then earlier
      else applyNote receiver project earlier (.segment (second :: tail)) := by
  simp [readNotes, noteReads, groupReads, startsFirst, startsSecond, flushNote,
    groupReads_continuations tail plain second [], runReads]

private theorem groupReads_discardPending (tail : List NoteComment)
    (plain : ∀ comment ∈ tail, commentStartsNote comment = false)
    (recent : NoteComment) (older : List NoteComment) (after : List (Option NoteComment)) :
    groupReads (tail.map some ++ none :: after) (recent :: older) = [.invalid] := by
  induction tail generalizing recent older with
  | nil => rfl
  | cons first rest ih =>
    have firstPlain := plain first (by simp)
    have restPlain : ∀ comment ∈ rest, commentStartsNote comment = false :=
      fun comment member => plain comment (by simp [member])
    simp [groupReads, firstPlain, ih restPlain]

/-- A nil comment stops the group without flushing its still-open note. -/
theorem readNotes_unflushedOnNil (receiver : Bool) (project : NoteProjection)
    (first : NoteComment) (tail : List NoteComment) (after : List (Option NoteComment))
    (notes : NotesMap) (starts : commentStartsNote first = true)
    (plain : ∀ comment ∈ tail, commentStartsNote comment = false) :
    readNotes receiver project [some (some first :: (tail.map some ++ none :: after))] notes =
      ⟨true, notes⟩ := by
  simp [readNotes, noteReads, groupReads, starts, flushNote,
    groupReads_discardPending tail plain first [] after, runReads, applyNote]

theorem readNotes_nilGroup (receiver : Bool) (project : NoteProjection) (notes : NotesMap) :
    readNotes receiver project [none] notes = ⟨true, notes⟩ := rfl

end GoLean.Go.Doc
