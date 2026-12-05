import GoDiff.Math.Bits.Tuple
import GoLean.Debug.ELF.PPCRelocations

open GoLean.Debug.ELF

def main : IO Unit := runTuple fun row => do
  match row with
  | [value] => return rPPCString value
  | [value, 1] => return rPPCString value ++ "|" ++ rPPCGoString value
  | _ => throw (IO.userError "expected a PowerPC relocation and optional paired output flag")
