import GoLean.Go.Doc.ReaderHelpers
import Init.Data.List.TakeDrop

namespace GoLean.Go.Doc

structure NoteMarkerMatch where
  marker : List Nat
  uid : List Nat
  suffix : List Nat

private def leadingNoteSpace (byte : Nat) : Bool := byte == 32 || byte == 9
private def noteUpper (byte : Nat) : Bool := 65 ≤ byte && byte ≤ 90

/-- Recognize the anchored Go note marker, capturing the original bytes.
The closing parenthesis is the first such byte after the opening one. -/
def noteMarkerMatch (text : List Nat) : Option NoteMarkerMatch := do
  let start := text.dropWhile leadingNoteSpace
  let marker := start.takeWhile noteUpper
  if marker.length < 2 then none else
    match start.drop marker.length with
    | 40 :: afterOpen =>
      let uid := afterOpen.takeWhile (· != 41)
      if uid.isEmpty then none else
        match afterOpen.drop uid.length with
        | 41 :: tail =>
          let suffix := match tail with | 58 :: rest => rest | _ => tail
          some ⟨marker, uid, suffix⟩
        | _ => none
    | _ => none

structure ReadNoteEntry where
  pos : Int
  endPos : Int
  uid : List Nat
  body : List Nat

/-- Go 1.27.0, src/go/doc/reader.go:490–492 and 518–536.
The projected comment-group operation supplies exact Text bytes and optional
endpoint positions, or signals a panic. The result is a single replacement
bucket; none means the reader never looks up or writes its notes map. -/
def readNote (receiver : Bool) (comments : Except Unit (List Nat × Option (Int × Int)))
    (notes : Option (List Nat → List ReadNoteEntry)) :
    Except Unit (Option (List Nat × List ReadNoteEntry)) :=
  match comments with
  | .error () => .error ()
  | .ok (text, span) =>
    match noteMarkerMatch text with
    | none => .ok none
    | some capture =>
      let body := clean capture.suffix
      if body.isEmpty then .ok none else
        match receiver, notes, span with
        | true, some old, some (pos, endPos) =>
          .ok (some (capture.marker, old capture.marker ++ [⟨pos, endPos, capture.uid, body⟩]))
        | _, _, _ => .error ()

theorem readNote_skip (receiver : Bool) (text : List Nat) (span : Option (Int × Int))
    (notes : Option (List Nat → List ReadNoteEntry))
    (skip : (noteMarkerMatch text).all (fun capture => (clean capture.suffix).isEmpty) = true) :
    readNote receiver (.ok (text, span)) notes = .ok none := by
  cases matched : noteMarkerMatch text with
  | none => simp [readNote, matched]
  | some capture =>
    simp [matched] at skip
    simp [readNote, matched, skip]

theorem readNote_append (text : List Nat) (pos endPos : Int) (capture : NoteMarkerMatch)
    (old : List Nat → List ReadNoteEntry) (hit : noteMarkerMatch text = some capture)
    (nonempty : (clean capture.suffix).isEmpty = false) :
    readNote true (.ok (text, some (pos, endPos))) (some old) =
      .ok (some (capture.marker,
        old capture.marker ++ [⟨pos, endPos, capture.uid, clean capture.suffix⟩])) := by
  simp [readNote, hit, nonempty]

theorem readNote_nilStorage (receiver : Bool) (text : List Nat) (span : Option (Int × Int))
    (capture : NoteMarkerMatch) (hit : noteMarkerMatch text = some capture)
    (nonempty : (clean capture.suffix).isEmpty = false) :
    readNote receiver (.ok (text, span)) none = .error () := by
  simp [readNote, hit, nonempty]

theorem readNote_commentFailure (receiver : Bool) (notes : Option (List Nat → List ReadNoteEntry)) :
    readNote receiver (.error ()) notes = .error () := rfl

end GoLean.Go.Doc
