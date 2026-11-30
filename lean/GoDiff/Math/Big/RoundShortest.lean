import GoLean.Math.Big.RoundShortest
import GoDiff.Math.Bits.Tuple

open GoLean.Math.Big.RoundShortest
open GoLean.Math.Big.DecimalRound (digits)

def main : IO Unit := runTuple fun row => do
  let [m,prec,exp] := row | throw (IO.userError "expected significand, precision and exponent")
  let value := decimalOfDyadic m.toNat (exp - Int.ofNat prec.toNat)
  let result := roundShortest value m.toNat prec.toNat exp
  let text := String.ofList ((digits result).map Char.ofNat)
  return s!"{text}:{result.exponent}"
