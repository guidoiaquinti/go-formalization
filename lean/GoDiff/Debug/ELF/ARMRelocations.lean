import GoDiff.Math.Bits.Tuple
import GoLean.Debug.ELF.ARMRelocations

open GoLean.Debug.ELF

def main : IO Unit := runTuple fun row => do
  match row with
  | [value] => return rARMString value
  | [value, 1] => return rARMString value ++ "|" ++ rARMGoString value
  | _ => throw (IO.userError "expected an ARM relocation value and optional paired output flag")
