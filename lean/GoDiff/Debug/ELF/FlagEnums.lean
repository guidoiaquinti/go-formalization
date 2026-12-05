import GoDiff.Math.Bits.Tuple
import GoLean.Debug.ELF.FlagEnums

open GoLean.Debug.ELF

def main : IO Unit := runTuple fun row => do
  let [input, table] := row | throw (IO.userError "expected native value and table")
  let value := UInt32.ofNat (input % (2^32)).toNat
  let names := flagFixtureNames table.toNat
  return String.intercalate "|" [
    progFlagString value, progFlagGoString value, sectionFlagString value, sectionFlagGoString value,
    dynFlagString input, dynFlagGoString input, dynFlag1String value, dynFlag1GoString value,
    flagName value names false, flagName value names true]
