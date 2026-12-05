import GoDiff.Math.Bits.Tuple
import GoLean.Go.Doc.ReadNote

open GoLean.Go.Doc

private def wire (bytes : List Nat) : String :=
  String.intercalate "," (bytes.map toString)

def main : IO Unit := runTuple fun row => do
  let receiver :: store :: textOK :: hasSpan :: pos :: endPos :: bytes := row
    | throw (IO.userError "missing readNote input")
  let text ← bytes.mapM (wordInput 8)
  let comments := if textOK == 0 then .error () else
    .ok (text.map BitVec.toNat, if hasSpan == 0 then none else some (pos, endPos))
  let notes := if store == 0 then none else some fun key =>
    if store == 2 && (key == [66, 85, 71] || key == [84, 79, 68, 79]) then [⟨1, 2, [], []⟩] else []
  match readNote (receiver == 1) comments notes with
  | .error () => return "panic"
  | .ok none => return "unchanged"
  | .ok (some (marker, entries)) =>
    let some added := entries.getLast? | throw (IO.userError "empty appended note bucket")
    return s!"{wire marker}:{entries.length}:{added.pos}:{added.endPos}:{wire added.uid}:{wire added.body}"
