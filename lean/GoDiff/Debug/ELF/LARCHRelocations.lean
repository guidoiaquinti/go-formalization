import GoDiff.Math.Bits.Tuple
import GoLean.Debug.ELF.LARCHRelocations

open GoLean.Debug.ELF

def main : IO Unit := runTuple fun row => do
  match row with
  | [value] => return rLARCHString value
  | [value, 1] => return rLARCHString value ++ "|" ++ rLARCHGoString value
  | _ => throw (IO.userError "expected a LoongArch relocation and optional paired output flag")
