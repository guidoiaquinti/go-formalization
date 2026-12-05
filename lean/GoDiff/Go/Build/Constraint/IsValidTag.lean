import GoDiff.Math.Bits.Tuple
import GoLean.Go.Build.Constraint.IsValidTag

def main : IO Unit := runTuple fun row => do
  let 0 :: runes := row | throw (IO.userError "expected tag row")
  return toString (GoLean.Go.Build.Constraint.isValidTag
    (runes.map (fun n => (n.toNat / 2, n.toNat % 2 == 1))))
