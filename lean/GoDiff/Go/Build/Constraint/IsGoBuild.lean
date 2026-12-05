import GoDiff.Math.Bits.Tuple
import GoLean.Go.Build.Constraint.IsGoBuild

def main : IO Unit := runTuple fun row => do
  let 0 :: bytes := row | throw (IO.userError "expected line bytes")
  let input ← bytes.mapM (wordInput 8)
  let recognized := GoLean.Go.Build.Constraint.isGoBuild input
  let expr := (GoLean.Go.Build.Constraint.splitGoBuild input).getD []
  return String.intercalate " " (toString recognized :: expr.map (fun b => toString b.toNat))
