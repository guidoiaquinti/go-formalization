import GoLean.Slices.PublicSort

namespace GoLean.Go.Doc

structure ImportGroupSpec (width : Nat) where
  identity : Nat
  position : Option (BitVec width)
  ending : Option (BitVec width)
  /-- None is no comment. A present option with no end panics. -/
  comment : Option (Option (BitVec width))

instance : Inhabited (ImportGroupSpec width) := ⟨⟨0, none, none, none⟩⟩

private def compareImports (a b : ImportGroupSpec width) : Except Unit Int := do
  let some first := a.position | throw ()
  let some second := b.position | throw ()
  return if first.toInt < second.toInt then -1 else if first.toInt > second.toInt then 1 else 0

private def orderedImports (width : Nat) (imports : List (ImportGroupSpec width)) :
    Except Unit (List (ImportGroupSpec width)) :=
  let sorted := GoLean.Slices.sliceSortFunc width (some imports) (some (fun _ => compareImports))
  if sorted.failure.isSome then .error () else .ok (sorted.values.getD [])

private structure ImportGroupRow (width : Nat) where
  spec : ImportGroupSpec width
  position : BitVec width
  nextEnd : BitVec width

private def checkImport (spec : ImportGroupSpec width) : Except Unit (ImportGroupRow width) := do
  let some pos := spec.position | throw ()
  let some ending := spec.ending | throw ()
  let some effective := spec.comment.getD (some ending) | throw ()
  return ⟨spec, pos, effective⟩

private def hasGap (before pos : BitVec width) : Bool := (pos - before).toInt > 2

private def scanImports (previous : BitVec width) :
    List (ImportGroupRow width) → List (ImportGroupRow width)
  | [] => []
  | row :: rest =>
    let following := scanImports row.nextEnd rest
    if hasGap previous row.position then row :: following else following

private def nilWhenEmpty (rows : List α) : Option (List α) :=
  if rows.isEmpty then none else some rows

/-- Go 1.27.0, src/go/doc/example.go:518–542. Sort a copy using the
    pinned unstable sort. A malformed position or end panics with no
    returned slice. Each gap uses native signed subtraction, starting
    with -2, and an inline comment's end takes precedence for the next
    gap. The source's nil-empty result is preserved. -/
def findImportGroupStarts1 (width : Nat) (imports : List (ImportGroupSpec width)) :
    Except Unit (Option (List (ImportGroupSpec width))) := do
  let sorted ← orderedImports width imports
  let rows ← sorted.mapM checkImport
  return nilWhenEmpty ((scanImports (BitVec.ofInt width (-2)) rows).map ImportGroupRow.spec)

/-- Go 1.27.0, src/go/doc/example.go:508–516. Map the helper output to
    a fresh nonnil slice of position values, even if it has no entries. -/
def findImportGroupStarts (width : Nat) (imports : List (ImportGroupSpec width)) :
    Except Unit (List (BitVec width)) := do
  let selected ← findImportGroupStarts1 width imports
  (selected.getD []).mapM fun spec => spec.position.elim (.error ()) .ok

private def adjacentStarts (previous : BitVec width) (rows : List (ImportGroupRow width)) :
    List (ImportGroupRow width) :=
  ((previous :: rows.map ImportGroupRow.nextEnd).zip rows).filterMap fun (before, row) =>
    if hasGap before row.position then some row else none

private theorem scanImports_spec (previous : BitVec width) (rows : List (ImportGroupRow width)) :
    scanImports previous rows = adjacentStarts previous rows := by
  induction rows generalizing previous with
  | nil => rfl
  | cons row rest ih =>
    cases gap : hasGap previous row.position <;>
      simp [scanImports, adjacentStarts, List.zip, List.zipWith, ih, gap]

theorem findImportGroupStarts1_adjacent (width : Nat) (imports : List (ImportGroupSpec width)) :
    findImportGroupStarts1 width imports = (do
      let sorted ← orderedImports width imports
      let rows ← sorted.mapM checkImport
      let selected := adjacentStarts (BitVec.ofInt width (-2)) rows
      return if selected.isEmpty then none else some (selected.map ImportGroupRow.spec)) := by
  simp only [findImportGroupStarts1, scanImports_spec, nilWhenEmpty, List.isEmpty_map]

private theorem scanImports_positions (previous : BitVec width) (rows : List (ImportGroupRow width))
    (same : ∀ row ∈ rows, row.spec.position = some row.position) :
    ((scanImports previous rows).map ImportGroupRow.spec).mapM
      (fun spec => spec.position.elim (.error ()) .ok) =
      (.ok ((scanImports previous rows).map ImportGroupRow.position) :
        Except Unit (List (BitVec width))) := by
  induction rows generalizing previous with
  | nil => rfl
  | cons row rest ih =>
    have head := same row (List.mem_cons_self ..)
    have tail : ∀ elem ∈ rest, elem.spec.position = some elem.position :=
      fun elem h => same elem (List.mem_cons_of_mem _ h)
    unfold scanImports
    split <;> simp [head, ih _ tail, bind, Except.bind, pure, Pure.pure, Except.pure]

private theorem checkedPositions (imports : List (ImportGroupSpec width))
    (rows : List (ImportGroupRow width)) (checked : imports.mapM checkImport = .ok rows) :
    ∀ row ∈ rows, row.spec.position = some row.position := by
  have headPosition (spec : ImportGroupSpec width) (row : ImportGroupRow width)
      (evaluated : checkImport spec = .ok row) : row.spec.position = some row.position := by
    unfold checkImport at evaluated
    cases h : spec.position <;> simp [h, pure, Pure.pure, Except.pure] at evaluated
    case some position =>
      cases e : spec.ending <;> simp [e] at evaluated
      case some ending =>
        cases c : spec.comment.getD (some ending) <;> simp [c] at evaluated
        case some effective => subst row; exact h
  induction imports generalizing rows with
  | nil =>
    simp [pure, Pure.pure, Except.pure] at checked
    subst rows
    simp
  | cons spec rest ih =>
    rw [List.mapM_cons] at checked
    cases first : checkImport spec with
    | error err => simp [first, bind, Except.bind] at checked
    | ok row =>
      cases tail : rest.mapM checkImport with
      | error err => simp [first, tail, bind, Except.bind] at checked
      | ok checkedRest =>
        simp [first, tail, bind, Except.bind, pure, Pure.pure, Except.pure] at checked
        subst rows
        intro item member
        rcases List.mem_cons.mp member with rfl | later
        · exact headPosition spec item first
        · exact ih checkedRest tail item later

theorem findImportGroupStarts_positions (width : Nat) (imports : List (ImportGroupSpec width)) :
    findImportGroupStarts width imports = (do
      let sorted ← orderedImports width imports
      let rows ← sorted.mapM checkImport
      return (adjacentStarts (BitVec.ofInt width (-2)) rows).map ImportGroupRow.position) := by
  unfold findImportGroupStarts findImportGroupStarts1
  cases sortedEq : orderedImports width imports with
  | error => rfl
  | ok sorted =>
    simp only [bind, Except.bind]
    cases checked : sorted.mapM checkImport with
    | error => rfl
    | ok rows =>
      simp only [pure, Pure.pure, Except.pure, nilWhenEmpty, scanImports_spec]
      have same := scanImports_positions (BitVec.ofInt width (-2)) rows
        (checkedPositions sorted rows checked)
      rw [scanImports_spec] at same
      generalize adjacentStarts (BitVec.ofInt width (-2)) rows = selected at same ⊢
      cases selected with
      | nil => rfl
      | cons head tail => exact same

end GoLean.Go.Doc
