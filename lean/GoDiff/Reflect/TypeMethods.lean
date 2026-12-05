import GoDiff.Math.Bits.Tuple
import GoLean.Reflect.TypeMethods

open GoLean.Reflect.TypeMethods

private def takeScripts : Nat → List Int → IO (List (List Bool) × List Int)
  | 0, data => pure ([], data)
  | count + 1, data => do
    let size :: rest := data | throw (IO.userError "missing callback script size")
    let (others, methods) ← takeScripts count (rest.drop size.toNat)
    return ((rest.take size.toNat).map (· == 1) :: others, methods)

def main : IO Unit := runTuple fun row => do
  let count :: data := row | throw (IO.userError "expected traversal count")
  let (scripts, methods) ← takeScripts count.toNat data
  let traversals := typeMethods (methods.map Int.toNat) scripts
  return "[" ++ String.intercalate ";" (traversals.map fun ids =>
    String.intercalate "," (ids.map toString)) ++ "]"
