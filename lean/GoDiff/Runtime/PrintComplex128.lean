import GoDiff.Math.Bits.Tuple
import GoLean.Runtime.PrintComplex128

open GoLean.Runtime.PrintComplex128

def main : IO Unit := runTuple fun row => do
  let [re, im] := row | throw (IO.userError "expected two binary64 carriers")
  let real ← wordInput 64 re
  let imaginary ← wordInput 64 im
  return String.ofList ((printcomplex128 real imaginary).map Char.ofNat)
