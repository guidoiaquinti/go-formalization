import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Internal.Fips140.Aes.Rotw

open GoLean.Crypto.Internal.Fips140.Aes

def main : IO Unit := runTuple fun row => do
  match row with
  | [word] => return toString (rotw (BitVec.ofNat 32 word.toNat)).toNat
  | _ => throw (IO.userError "expected one AES word")
