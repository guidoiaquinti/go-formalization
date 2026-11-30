import GoLean.Math.Big.ModSqrtTonelli
import GoDiff.Math.Bits.Tuple

open GoLean.Math.Big.ModSqrtTonelli

def main : IO Unit := runTuple fun row => do
  let [operation, x, p] := row
    | throw (IO.userError "expected operation, signed input and modulus")
  match operation with
  | 0 =>
    match modSqrt x p with
    | .root value => return toString value
    | .noRoot => return "no root"
    | .panic message => return "panic: " ++ message
    | .outsideDomain => throw (IO.userError "outside modular square root domain")
  | 1 =>
    match tonelliShanks x p.toNat with
    | some value => return toString value
    | none => throw (IO.userError "Tonelli-Shanks did not find a root")
  | _ => throw (IO.userError "unknown modular square root operation")
