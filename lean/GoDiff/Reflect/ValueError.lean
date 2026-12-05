import GoDiff.Math.Bits.Tuple
import GoLean.Reflect.ValueError

open GoLean.Reflect

def main : IO Unit := runTuple fun row => do
  let width :: code :: points := row | throw (IO.userError "expected width, kind and method code points")
  let kind ← wordInput width.toNat code
  let method := String.ofList (points.map fun point => Char.ofNat point.toNat)
  let result := valueErrorError method kind
  return String.intercalate "." (result.toUTF8.toList.map toString)
