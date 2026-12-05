import GoDiff.Math.Bits.Tuple
import GoLean.Runtime.PrintComplex64

open GoLean.Runtime.PrintComplex64

def main : IO Unit := runTuple fun row => do
  let [re, im] := row | throw (IO.userError "expected two binary32 carriers")
  let real ← wordInput 32 re
  let imaginary ← wordInput 32 im
  return String.ofList ((printcomplex64 real imaginary).map Char.ofNat)
