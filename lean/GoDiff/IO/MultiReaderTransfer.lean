import GoDiff.Math.Bits.Tuple
import GoLean.IO.MultiReader

open GoLean.IO

private def pairs : List Int → List (Nat × Nat)
  | n :: err :: rest => (n.toNat, err.toNat) :: pairs rest
  | _ => []

def main : IO Unit := runTuple fun row => do
  let _ :: payload := row | throw (IO.userError "expected case marker")
  let steps := pairs payload
  let (size, written, err, remaining) := multiReaderWriteTo steps
  let (n, failure, rest) := multiReaderWriteToWithBuffer steps
  return s!"{size} {written} {err} {remaining} | {n} {failure} {rest}"
