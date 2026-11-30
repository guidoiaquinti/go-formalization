import GoLean.Math.Big.FloatObservers
import GoDiff.Math.Bits.Tuple

open GoLean.Math.Big.FloatObservers

def main : IO Unit := runTuple fun row => do
  let [tag, sign, precision, exponent, lo, hi, acc, mode] := row |
    throw (IO.userError "expected floating-point metadata")
  let form := if tag == 0 then FloatForm.zero else if tag == 1 then FloatForm.finite else FloatForm.infinite
  let mantissa := lo.toNat + hi.toNat * 2^64
  let x : FloatView := ⟨form,sign != 0,precision.toNat,exponent,mantissa,
    if hi == 0 then 64 else 128,mode.toNat,acc⟩
  return s!"{floatSign x}|{floatSignbit x}|{floatIsInf x}|{floatIsInt x}|{floatPrec x}|{floatMinPrec x}|{floatAcc x}|{floatMode x}|{accuracyString acc}|{roundingModeString mode.toNat}"
