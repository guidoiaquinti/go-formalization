import GoDiff.Math.Bits.Tuple
import GoLean.Compress.Bzip2.CRC

open GoLean.Compress.Bzip2

def main : IO Unit := runTuple fun row => do
  let initial :: bytes := row | throw (IO.userError "expected initial CRC")
  if initial == -1 then
    return String.intercalate "," (initCRC.toList.map (toString ∘ BitVec.toNat))
  let initial ← wordInput 32 initial
  let bytes ← bytes.mapM (wordInput 8)
  return toString (updateCRC initial bytes).toNat
