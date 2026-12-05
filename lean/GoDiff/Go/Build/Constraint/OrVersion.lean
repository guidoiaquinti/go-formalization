import GoDiff.Math.Bits.Tuple
import GoLean.Go.Build.Constraint.OrVersion

def main : IO Unit := runTuple fun row => do
  let [x, y] := row | throw (IO.userError "expected two signed versions")
  return s!"{GoLean.Go.Build.Constraint.orVersion x y} {GoLean.Go.Build.Constraint.andVersion x y}"
