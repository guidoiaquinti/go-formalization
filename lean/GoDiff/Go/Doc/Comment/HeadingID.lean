import GoLean.Go.Doc.Comment.HeadingID
import GoDiff.Math.Bits.Tuple

open GoLean.Go.Doc.Comment

def main : IO Unit := runTuple fun input => do
  let mode :: present :: length :: data := input
    | throw (IO.userError "incomplete heading dispatch row")
  if length < 0 || data.length < length.toNat then
    throw (IO.userError "invalid heading byte count")
  let text ← (data.take length.toNat).mapM (wordInput 8)
  let callbackBytes ← (data.drop length.toNat).mapM (wordInput 8)
  let heading := if present == 0 then none else some (.plain text .empty)
  let printer := match mode with
    | 0 => none
    | 1 => some none
    | 2 => some (some fun _ => some (callbackBytes.map BitVec.toNat))
    | _ => some (some fun _ => none)
  let outcome := headingID printer heading
  let result := match outcome.result with
    | none => ["panic"]
    | some bytes => "ok" :: bytes.map toString
  return String.intercalate "," (toString outcome.calls.length :: result)
