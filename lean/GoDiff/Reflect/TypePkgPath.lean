import GoDiff.Math.Bits.Tuple
import GoLean.Reflect.TypePkgPath

open GoLean.Reflect.TypePkgPath

def main : IO Unit := runTuple fun row => do
  let named :: present :: codePoints := row |
    throw (IO.userError "expected name flag, metadata flag and path")
  let path := String.ofList (codePoints.map fun point => Char.ofNat point.toNat)
  return "|" ++ typePkgPath (named == 1) (if present == 1 then some path else none)
