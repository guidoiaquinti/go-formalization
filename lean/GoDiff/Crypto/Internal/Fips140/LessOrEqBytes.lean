import GoLean.Crypto.Internal.Fips140.LessOrEqBytes
import GoDiff.Math.Bits.Tuple

open GoLean.Crypto.Internal.Fips140

def main : IO Unit := runTuple fun row => do
  let leftSize :: input := row | throw (IO.userError "expected size of first operand")
  let bytes ← input.mapM (wordInput 8)
  return toString (constantTimeLessOrEqBytes (bytes.take leftSize.toNat) (bytes.drop leftSize.toNat))
