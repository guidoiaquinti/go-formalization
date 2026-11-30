import GoLean.Math.Big.ModInverse
import GoDiff.Math.Bits.Tuple

open GoLean.Math.Big.ModInverse

def main : IO Unit := runTuple fun row => do
  let [operation, base, modulus] := row
    | throw (IO.userError "expected operation, base and modulus")
  let result ← match operation with
    | 0 => pure (intModInverse true base modulus)
    | 1 => pure (intModInverse false base modulus)
    | 2 => pure (natModInverse base.toNat modulus.toNat)
    | _ => throw (IO.userError "unknown modular inverse operation")
  return match result with
    | .value value => toString value
    | .noInverse => "no inverse"
    | .divideByZero => "divide by zero"
    | .nilPointer => "nil pointer"
