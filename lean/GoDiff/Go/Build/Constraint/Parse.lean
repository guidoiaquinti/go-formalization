import GoDiff.Math.Bits.Tuple
import GoLean.Go.Build.Constraint.Parse

open GoLean.Go.Build.Constraint

def main : IO Unit := runTuple fun row => do
  let 0 :: values := row | throw (IO.userError "expected constraint row")
  let bytes ← values.mapM (wordInput 8)
  let render := fun kind (payload : List (BitVec 8)) =>
    String.intercalate " " (kind :: payload.map (fun b => toString b.toNat))
  return parseConstraint bytes (render "modern") (render "legacy") "reject"
