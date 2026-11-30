import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.ReformatArray

open GoLean.Encoding.Json

def main : IO Unit := runTuple fun row => do
  let mode :: depth :: tail := row | throw (IO.userError "expected mode and depth")
  let noContainer : ReformatContainer := fun dst _ _ => (dst, 0, 2)
  let element : ReformatContainer := fun dst src d =>
    reformatValue {} dst src d noContainer noContainer
  let r := reformatArray (mode % 2 == 1) (mode ≥ 2) [] [9] [35] (tail.map Int.toNat)
    depth.toNat element
  let index := (r.index.map Int.ofNat).getD (-1)
  return s!"{r.consumed} {r.issue} {index}|" ++ String.intercalate "," (r.output.map toString)
