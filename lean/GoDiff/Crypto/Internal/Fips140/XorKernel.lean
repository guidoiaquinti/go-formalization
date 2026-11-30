import GoLean.Crypto.Internal.Fips140.XorKernel
import GoDiff.Math.Bits.Tuple

open GoLean.Crypto.Internal.Fips140.XorKernel

def main : IO Unit := runTuple fun row => do
  let dst :: a :: b :: count :: raw := row | throw (IO.userError "expected XOR kernel row")
  let memory ← raw.mapM (wordInput 8)
  return String.intercalate "," ((xorBytes memory dst.toNat a.toNat b.toNat count.toNat).map
    fun byte => toString byte.toNat)
