import GoDiff.Math.Bits.Tuple
import GoLean.Debug.ELF.AlphaRelocations

open GoLean.Debug.ELF

def main : IO Unit := runTuple fun row => do
  match row with
  | [value] => return rALPHAString value
  | [value, 1] => return rALPHAString value ++ "|" ++ rALPHAGoString value
  | _ => throw (IO.userError "expected an Alpha relocation value and optional paired output flag")
