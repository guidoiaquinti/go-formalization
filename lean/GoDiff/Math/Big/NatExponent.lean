import GoLean.Math.Big.NatExponent
import GoDiff.Math.Bits.Tuple

open GoLean.Math.Big.NatExponent

def main : IO Unit := runTuple fun row => do
  let [operation, base, exponent, modulus] := row
    | throw (IO.userError "expected operation, base, exponent and modulus")
  let value ← match operation.toNat with
    | 0 => pure (expNN base.toNat exponent.toNat modulus.toNat)
    | 1 => pure (expNNMontgomery base.toNat exponent.toNat modulus.toNat)
    | 2 => pure (expNNMontgomeryEven base.toNat exponent.toNat modulus.toNat)
    | _ => throw (IO.userError "unknown natural exponent operation")
  return toString value
