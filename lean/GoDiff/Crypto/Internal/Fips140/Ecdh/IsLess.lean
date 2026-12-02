import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Internal.Fips140.Ecdh.IsLess

open GoLean.Crypto.Internal.Fips140.Ecdh

def main : IO Unit := runTuple fun row => do
  let size :: bytes := row | throw (IO.userError "expected left length and operands")
  let input ← bytes.mapM (wordInput 8)
  match isLess (input.take size.toNat) (input.drop size.toNat) with
  | .error message => return message
  | .ok less => return toString less
