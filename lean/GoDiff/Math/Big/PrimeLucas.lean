import GoLean.Math.Big.PrimeLucas
import GoDiff.Math.Bits.Tuple

open GoLean.Math.Big.PrimeLucas

def main : IO Unit := runTuple fun row => do
  let [n] := row | throw (IO.userError "expected a natural number")
  return match probablyPrimeLucas n.toNat with
    | .probable => "true"
    | .composite => "false"
    | .parameterLimit => "parameter limit"
    | .underflow => "underflow"
