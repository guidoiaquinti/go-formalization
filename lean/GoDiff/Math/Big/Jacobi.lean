import GoLean.Math.Big.Jacobi
import GoDiff.Math.Bits.Tuple

def main : IO Unit := runTuple fun row => do
  let [x,y] := row | throw (IO.userError "expected numerator and denominator")
  return match GoLean.Math.Big.jacobi x y with
  | .ok value => toString value
  | .error diagnostic => "panic:" ++ diagnostic
