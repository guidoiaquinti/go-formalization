import GoDiff.Math.Bits.Tuple
import GoLean.Debug.ELF.MIPSRelocations

open GoLean.Debug.ELF

def main : IO Unit := runTuple fun row => do
  match row with
  | [value] => return rMIPSString value
  | [value, 1] => return rMIPSString value ++ "|" ++ rMIPSGoString value
  | _ => throw (IO.userError "expected a MIPS relocation and optional paired output flag")
