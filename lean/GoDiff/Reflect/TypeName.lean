import GoDiff.Math.Bits.Tuple
import GoLean.Reflect.TypeName

open GoLean.Reflect.TypeName

def main : IO Unit := runTuple fun row => do
  let named :: points := row | throw (IO.userError "expected name flag and type display")
  let display := String.ofList (points.map fun point => Char.ofNat point.toNat)
  return "|" ++ typeName (named == 1) display
