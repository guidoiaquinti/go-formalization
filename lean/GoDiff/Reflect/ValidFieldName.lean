import GoDiff.Math.Bits.Tuple
import GoLean.Reflect.ValidFieldName

open GoLean.Reflect.ValidFieldName

def main : IO Unit := runTuple fun row => do
  let 1 :: bytes := row | throw (IO.userError "expected identifier byte input")
  return toString (isValidFieldName (bytes.map Int.toNat))
