import GoLean.Math.Big.Mod2
import GoDiff.Math.Bits.Tuple

open GoLean.Math.Big.Mod2

def main : IO Unit := runTuple fun row => do
  let [wordBits, width, x, y] := row
    | throw (IO.userError "expected word size, width and two natural values")
  let result := subMod2N x.toNat y.toNat width.toNat wordBits.toNat false
  let shared := subMod2N x.toNat x.toNat width.toNat wordBits.toNat true
  return s!"{trunc x.toNat width.toNat}|{result}|{shared}"
