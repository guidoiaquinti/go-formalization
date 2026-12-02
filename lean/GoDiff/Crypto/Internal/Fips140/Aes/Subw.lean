import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Internal.Fips140.Aes.Subw

open GoLean.Crypto.Internal.Fips140.Aes

def main : IO Unit := runTuple fun row => do
  match row with
  | [word] => return toString (subw (BitVec.ofNat 32 word.toNat)).toNat
  | _ => throw (IO.userError "expected one AES word")
