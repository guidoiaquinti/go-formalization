import GoDiff.Math.Bits.Tuple
import GoLean.Reflect.EnumString

open GoLean.Reflect

def main : IO Unit := runTuple fun row => do
  let [width, value] := row | throw (IO.userError "expected enum word width and unsigned value")
  let bits ← wordInput width.toNat value
  return kindString bits ++ " " ++ chanDirString bits
