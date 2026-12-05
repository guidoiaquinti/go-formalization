import GoDiff.Math.Bits.Tuple
import GoLean.Go.Doc.ReadNotes

open GoLean.Go.Doc

private def wire (bytes : List Nat) : String := String.intercalate "," (bytes.map toString)

private def readComment (row : List Int) : IO (Option NoteComment) := do
  if row == [-1] then return none
  let pos :: endPos :: raw := row | throw (IO.userError "incomplete comment")
  return some ⟨(← raw.mapM (wordInput 8)).map BitVec.toNat, pos, endPos⟩

private structure Projection where
  start : Int
  last : Int
  endPos : Int
  body : List Nat

private def readProjection (row : List Int) : IO Projection := do
  let start :: last :: endPos :: raw := row | throw (IO.userError "incomplete projection")
  return ⟨start, last, endPos, (← raw.mapM (wordInput 8)).map BitVec.toNat⟩

private def renderEntry (note : ReadNoteEntry) : String :=
  s!"{note.pos}:{note.endPos}:{wire note.uid}:{wire note.body}"

def main : IO Unit := runTuple fun row => do
  let [receiver :: store :: rest, rawProjection] := row.splitOn (-9) |
    throw (IO.userError "invalid reader.readNotes row")
  let groups ← ((rest.splitOn (-8)).drop 1).mapM fun group =>
    if group == [-1] then pure none else
    some <$> (((group.splitOn (-7)).drop 1).mapM readComment)
  let projections ← ((rawProjection.splitOn (-8)).drop 1).mapM readProjection
  let project : NoteProjection := fun comments => do
    let some first := comments.head? | throw ()
    let some last := comments.getLast? | throw ()
    let some found := projections.find? (fun row => row.start == first.pos && row.last == last.pos)
      | throw ()
    return (found.body, some (first.pos, found.endPos))
  let markers := [[66,85,71], [84,79,68,79], [87,65,82,78], [90,90]]
  let notes : NotesMap := if store == 0 then none else some fun key =>
    if store == 2 && (key == [66,85,71] || key == [84,79,68,79]) then [⟨1,2,[],[]⟩] else []
  let observed := readNotes (receiver == 1) project groups notes
  let state := match observed.notes with
    | none => "nil"
    | some lookup => String.intercalate ";" (markers.filterMap fun marker =>
      match lookup marker with
      | [] => none
      | notes => some (wire marker ++ "=" ++ String.intercalate "|" (notes.map renderEntry)))
  return (if observed.panicked then "panic@" else "ok@") ++ state
