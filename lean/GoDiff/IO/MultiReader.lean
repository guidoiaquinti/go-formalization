import GoDiff.Math.Bits.Tuple
import GoLean.IO.MultiReader

open GoLean.IO

private def pairs : List Int → List (Nat × Nat)
  | n :: tag :: rest => (n.toNat, tag.toNat) :: pairs rest
  | _ => []

def main : IO Unit := runTuple fun row => do
  let mode :: payload := row | throw (IO.userError "expected operation profile")
  if mode = 0 then
    return String.intercalate " " ("readers" :: (multiReader payload).map toString)
  else if mode = 1 then
    let (n, eof, buffer) := eofReaderRead payload
    return String.intercalate " " (toString n :: toString eof :: buffer.map toString)
  else if mode = 3 then
    let (n, tag, remaining, calls) := multiReaderReadTrace (pairs payload)
    let rest := String.intercalate ";" (remaining.map fun (count, status) => s!"{count},{status}")
    return s!"{n} {tag} {remaining.length} {calls.length} | {rest}"
  else
    let (n, tag, remaining) := multiReaderRead (pairs payload)
    return s!"{n} {tag} {remaining}"
