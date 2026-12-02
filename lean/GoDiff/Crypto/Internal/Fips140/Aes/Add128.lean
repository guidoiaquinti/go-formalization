import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Internal.Fips140.Aes.Add128

open GoLean.Crypto.Internal.Fips140.Aes

def main : IO Unit := runTuple fun row => do
  match row with
  | [lo, hi, x] =>
    let (newLo, newHi) := add128 (← wordInput 64 lo) (← wordInput 64 hi) (← wordInput 64 x)
    return s!"{newLo.toNat} {newHi.toNat}"
  | _ => throw (IO.userError "expected three unsigned words")
