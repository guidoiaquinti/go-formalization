import GoLean.Math.Big.NatRem
import GoDiff.Math.Bits.Tuple

def main : IO Unit := runTuple fun row => do
  let [u, v, mark] := row
    | throw (IO.userError "expected dividend, divisor and stack mark")
  let (result, saved) := GoLean.Math.Big.NatRem.rem u.toNat v.toNat mark.toNat
  let text := result.elim "division by zero" toString
  return s!"{text}|{saved}"
