import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Gob.IsExported

def main : IO Unit := runTuple fun row => do
  let 0 :: raw := row | throw (IO.userError "expected a name row")
  let bytes ← raw.mapM (fun byte => return (← wordInput 8 byte).toNat)
  return toString (GoLean.Encoding.Gob.gobIsExported bytes)
