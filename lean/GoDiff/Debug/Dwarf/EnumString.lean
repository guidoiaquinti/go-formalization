import GoDiff.Math.Bits.Tuple
import GoLean.Debug.Dwarf.EnumString

open GoLean.Debug.Dwarf

def main : IO Unit := runTuple fun row => do
  let [attr, cls] := row | throw (IO.userError "expected DWARF attribute and class")
  let attr ← wordInput 32 attr
  return String.intercalate " " [attrString attr, attrGoString attr, classString cls, classGoString cls]
