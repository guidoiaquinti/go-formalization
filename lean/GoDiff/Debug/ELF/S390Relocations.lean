import GoDiff.Math.Bits.Tuple
import GoLean.Debug.ELF.S390Relocations

open GoLean.Debug.ELF

def main : IO Unit := runTuple fun row => do
  match row with
  | [value] => return r390String value
  | [value, 1] => return r390String value ++ "|" ++ r390GoString value
  | _ => throw (IO.userError "expected an S/390 relocation and optional paired output flag")
