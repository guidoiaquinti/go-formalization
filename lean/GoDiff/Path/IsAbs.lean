import GoDiff.Math.Bits.Tuple
import GoLean.Path.IsAbs

def main : IO Unit := runTuple fun row => do
  let 0 :: raw := row | throw (IO.userError "expected marker followed by path bytes")
  let bytes ← raw.mapM fun byte => return (← wordInput 8 byte).toNat.toUInt8
  return if GoLean.Path.isAbs bytes then "1" else "0"
