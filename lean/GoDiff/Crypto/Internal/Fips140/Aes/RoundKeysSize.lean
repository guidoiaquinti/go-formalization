import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Internal.Fips140.Aes.RoundKeysSize

open GoLean.Crypto.Internal.Fips140.Aes

def main : IO Unit := runTuple fun row => do
  match row with
  | [0] => return (roundKeysSize 64 none).map toString |>.getD "panic"
  | [1, rounds, width] => return (roundKeysSize width.toNat (some rounds)).map toString |>.getD "panic"
  | _ => throw (IO.userError "expected AES round count")
