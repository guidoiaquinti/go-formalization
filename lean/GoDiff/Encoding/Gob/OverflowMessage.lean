import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Gob.OverflowMessage

def main : IO Unit := runTuple fun row => do
  let 0 :: bytes := row | throw (IO.userError "expected a name row")
  let name ← bytes.mapM (fun byte => return (← wordInput 8 byte).toNat.toUInt8)
  return String.intercalate " " ((GoLean.Encoding.Gob.overflowMessage name).map
    fun byte => toString byte.toNat)
