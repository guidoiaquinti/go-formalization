import GoDiff.Math.Bits.Tuple
import GoLean.Debug.ELF.ObjectEnums

open GoLean.Debug.ELF

def main : IO Unit := runTuple fun row => do
  let [op, value] := row | throw (IO.userError "expected enum group and value")
  if op == 0 then
    let x := UInt16.ofNat value.toNat
    return String.intercalate "|" [machineString x, machineGoString x, objectTypeString x, objectTypeGoString x]
  let sectionValue := UInt32.ofNat (value % (2^32)).toNat
  return String.intercalate "|" [progTypeString value, progTypeGoString value, sectionTypeString sectionValue, sectionTypeGoString sectionValue]
