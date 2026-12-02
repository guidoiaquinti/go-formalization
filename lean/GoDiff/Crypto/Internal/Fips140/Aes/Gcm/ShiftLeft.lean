import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Internal.Fips140.Aes.Gcm.ShiftLeft

open GoLean.Crypto.Internal.Fips140.Aes.Gcm

def main : IO Unit := runTuple fun row => do
  let bytes ← row.mapM (wordInput 8)
  if bytes.length != 16 then
    throw (IO.userError "expected sixteen CMAC block bytes")
  let (carry, shifted) := shiftLeft bytes
  return String.intercalate " " ((carry.toNat :: shifted.map BitVec.toNat).map toString)
