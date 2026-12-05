import GoDiff.Math.Bits.Tuple
import GoLean.Debug.ELF.RISCVRelocations

open GoLean.Debug.ELF

def main : IO Unit := runTuple fun row => do
  match row with
  | [value] => return rRISCVString value
  | [value, 1] => return rRISCVString value ++ "|" ++ rRISCVGoString value
  | _ => throw (IO.userError "expected a RISC-V relocation and optional paired output flag")
