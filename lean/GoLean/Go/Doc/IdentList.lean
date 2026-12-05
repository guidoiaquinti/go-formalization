import GoLean.Unicode.Classification
import GoLean.Unicode.Utf8.DecodeRuneInString
import Init.Data.List.TakeDrop
import Init.Data.List.Sublist

namespace GoLean.Go.Doc

inductive IdentCell where
  | source (identity : Nat) (name : List Nat)
  | underscore

structure IdentView where
  length : Nat
  backing : Option (List (Option IdentCell))

private def isExportedCell : IdentCell → Bool
  | .underscore => false
  | .source _ name =>
    GoLean.Unicode.Classification.isUpper
      (Int.ofNat (GoLean.Unicode.Utf8.decodeRuneInString name).1)

private def compact : List (Option IdentCell) → Bool × List (Option IdentCell)
  | [] => (true, [])
  | none :: _ => (false, [])
  | some id :: tail =>
    let (ok, kept) := compact tail
    (ok, if isExportedCell id then some id :: kept else kept)

private def replacePrivate : List (Option IdentCell) → Option Bool × List (Option IdentCell)
  | [] => (some false, [])
  | none :: tail => (none, none :: tail)
  | some id :: tail =>
    let exported := isExportedCell id
    let (ok, updated) := replacePrivate tail
    (ok.map (exported || ·), some (if exported then id else .underscore) :: updated)

private def visible (view : IdentView) : List (Option IdentCell) :=
  (view.backing.getD []).take view.length

private def writeFront (view : IdentView) (written : List (Option IdentCell)) : IdentView :=
  { view with backing := view.backing.map fun cells => written ++ cells.drop written.length }

/-- Go 1.27.0, src/go/doc/exports.go:16–25. The output length is absent on
panic. The write index never exceeds the read index, so the scan reads
the original entries while the selected identities overwrite the prefix. -/
def filterIdentList (view : IdentView) : Option Nat × IdentView :=
  let (ok, kept) := compact (visible view)
  (if ok then some kept.length else none, writeFront view kept)

/-- Go 1.27.0, src/go/doc/exports.go:59–68. Private identifiers are replaced
at the same index with the package's shared underscore; a reached nil
stops writes and raises a panic. -/
def updateIdentList (view : IdentView) : Option Bool × IdentView :=
  let (ok, updated) := replacePrivate (visible view)
  (ok, writeFront view updated)

private def keptCell : Option IdentCell → Bool
  | none => false
  | some id => isExportedCell id

private def updatedCell : Option IdentCell → Option IdentCell :=
  Option.map fun id => if isExportedCell id then id else .underscore

private theorem compact_reference (cells : List (Option IdentCell)) :
    compact cells =
      (cells.all Option.isSome, (cells.takeWhile Option.isSome).filter keptCell) := by
  induction cells with
  | nil => rfl
  | cons cell tail ih =>
    cases cell with
    | none => rfl
    | some id =>
      cases h : isExportedCell id <;> simp [compact, ih, keptCell, h]

private theorem replace_reference (cells : List (Option IdentCell)) :
    replacePrivate cells =
      (if cells.all Option.isSome then some (cells.any keptCell) else none,
       (cells.takeWhile Option.isSome).map updatedCell ++
        cells.drop (cells.takeWhile Option.isSome).length) := by
  induction cells with
  | nil => rfl
  | cons cell tail ih =>
    cases cell with
    | none => rfl
    | some id =>
      cases good : tail.all Option.isSome <;>
        simp [replacePrivate, ih, good, keptCell, updatedCell]

theorem filterIdentList_spec (view : IdentView) :
    let cells := (view.backing.getD []).take view.length
    let kept := (cells.takeWhile Option.isSome).filter keptCell
    filterIdentList view =
      (if cells.all Option.isSome then some kept.length else none,
       ⟨view.length, view.backing.map fun original => kept ++ original.drop kept.length⟩) := by
  simp [filterIdentList, compact_reference, visible, writeFront]

theorem updateIdentList_spec (view : IdentView) :
    let cells := (view.backing.getD []).take view.length
    let visited := cells.takeWhile Option.isSome
    updateIdentList view =
      (if cells.all Option.isSome then some (cells.any keptCell) else none,
       ⟨view.length, view.backing.map fun original =>
         visited.map updatedCell ++ cells.drop visited.length ++ original.drop cells.length⟩) := by
  have fits : ((visible view).takeWhile Option.isSome).length ≤ (visible view).length :=
    (List.takeWhile_sublist Option.isSome).length_le
  have filled := Nat.add_sub_of_le fits
  simp [updateIdentList, replace_reference, writeFront, visible] at filled ⊢
  rw [filled]

end GoLean.Go.Doc
