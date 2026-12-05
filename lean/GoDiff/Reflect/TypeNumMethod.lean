import GoDiff.Math.Bits.Tuple
import GoLean.Reflect.TypeNumMethod

open GoLean.Reflect.TypeNumMethod

def main : IO Unit := runTuple fun row => do
  let [interface, exported, hidden] := row |
    throw (IO.userError "expected interface flag and exported and hidden method counts")
  return toString (typeNumMethod (interface != 0) (exported.toNat + hidden.toNat) exported.toNat)
