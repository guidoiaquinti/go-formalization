import GoLean.Math.Big.ModSqrtShort
import GoDiff.Math.Bits.Tuple

open GoLean.Math.Big.ModSqrtShort

def main : IO Unit := runTuple fun row => do
  let [branch, x, modulus] := row
    | throw (IO.userError "expected branch, signed operand and positive modulus")
  match branch with
  | 0 => return toString (sqrt3Mod4 x modulus.toNat)
  | 1 => return toString (sqrt5Mod8 x modulus.toNat)
  | _ => throw (IO.userError "unknown modular square root branch")
