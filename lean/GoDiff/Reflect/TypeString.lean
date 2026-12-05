import GoDiff.Math.Bits.Tuple
import GoLean.Reflect.TypeString

open GoLean.Reflect.TypeString

def main : IO Unit := runTuple fun row => do
  let flag :: bytes := row | throw (IO.userError "missing extra-star flag")
  let output := typeString (flag == 1) (bytes.map (·.toNat.toUInt8))
  return "bytes:" ++ String.intercalate "," (output.map fun byte => toString byte.toNat)
