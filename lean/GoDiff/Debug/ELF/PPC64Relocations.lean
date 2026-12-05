import GoDiff.Math.Bits.Tuple
import GoLean.Debug.ELF.PPC64Relocations

open GoLean.Debug.ELF

def main : IO Unit := runTuple fun row => do
  match row with
  | [value] => return rPPC64String value
  | [value, 1] => return rPPC64String value ++ "|" ++ rPPC64GoString value
  | _ => throw (IO.userError "expected a PowerPC64 relocation and optional paired output flag")
