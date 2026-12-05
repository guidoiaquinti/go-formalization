import GoDiff.Math.Bits.Tuple
import GoLean.Debug.ELF.AARCH64Relocations

open GoLean.Debug.ELF

def main : IO Unit := runTuple fun row => do
  match row with
  | [value] => return rAARCH64String value
  | [value, 1] => return rAARCH64String value ++ "|" ++ rAARCH64GoString value
  | _ => throw (IO.userError "expected an AArch64 relocation and optional paired output flag")
