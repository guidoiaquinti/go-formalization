import GoDiff.Math.Bits.Tuple
import GoLean.Debug.ELF.SymbolEnums

open GoLean.Debug.ELF

def main : IO Unit := runTuple fun row => do
  match row with
  | [0, value] =>
    return String.intercalate "|" [
      symBindString value, symBindGoString value, symTypeString value, symTypeGoString value,
      symVisString value, symVisGoString value, compressionTypeString value, compressionTypeGoString value]
  | [1, value] =>
    let byte := UInt8.ofNat value.toNat
    return s!"{stBind byte}|{stType byte}|{stVisibility byte}"
  | [2, bind, typ] => return toString (stInfo bind typ).toNat
  | _ => throw (IO.userError "incomplete symbol profile")
