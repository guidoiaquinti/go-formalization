import GoDiff.Math.Bits.Tuple
import GoLean.Runtime.PrintBool

open GoLean.Runtime.PrintBool

def main : IO Unit := runTuple fun row => do
  match row with
  | [0] => return printbool false
  | [1] => return printbool true
  | _ => throw (IO.userError "expected one Boolean encoded as 0 or 1")
