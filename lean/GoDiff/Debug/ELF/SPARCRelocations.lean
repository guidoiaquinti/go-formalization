import GoDiff.Math.Bits.Tuple
import GoLean.Debug.ELF.SPARCRelocations

open GoLean.Debug.ELF

def main : IO Unit := runTuple fun row => do
  match row with
  | [value] => return rSPARCString value
  | [value, 1] => return rSPARCString value ++ "|" ++ rSPARCGoString value
  | _ => throw (IO.userError "expected a SPARC relocation and optional paired output flag")
