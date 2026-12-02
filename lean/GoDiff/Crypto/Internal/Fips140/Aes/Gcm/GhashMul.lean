import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Internal.Fips140.Aes.Gcm.GhashMul

open GoLean.Crypto.Internal.Fips140.Aes.Gcm

def main : IO Unit := runTuple fun row => do
  match row with
  | [x, y] => return toString (ghashMul (← wordInput 32 x) (← wordInput 32 y)).toNat
  | _ => throw (IO.userError "expected two unsigned 32-bit words")
