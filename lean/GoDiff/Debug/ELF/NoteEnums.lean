import GoDiff.Math.Bits.Tuple
import GoLean.Debug.ELF.NoteEnums

open GoLean.Debug.ELF

private def fixtureNames : Nat → List (Nat × String)
  | 0 => []
  | 1 => [(4,"four"), (1,"one"), (2,"two")]
  | 2 => [(3,"first"), (3,"alias"), (6,"six")]
  | _ => [(7,"seven"), (0,"zero"), (0xffffffff,"upper")]

def main : IO Unit := runTuple fun row => do
  let [input, table] := row | throw (IO.userError "expected native value and table")
  let value := (input % (2^32)).toNat
  let names := fixtureNames table.toNat
  return String.intercalate "|" [
    dynTagString input, dynTagGoString input, nTypeString input, nTypeGoString input,
    formatEnumName value names false, formatEnumName value names true]
