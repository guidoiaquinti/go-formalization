import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Internal.Fips140.Aes.BlockSize

def main : IO Unit := runTuple fun row => do
  let [profile] := row | throw (IO.userError "expected receiver profile")
  let receiver := if profile < 0 then none else some profile.toNat
  let sizes := [GoLean.Crypto.Internal.Fips140.Aes.blockSize receiver,
    GoLean.Crypto.Internal.Fips140.Aes.cbcEncrypterBlockSize receiver,
    GoLean.Crypto.Internal.Fips140.Aes.cbcDecrypterBlockSize receiver]
  return String.intercalate "|" (sizes.map toString)
