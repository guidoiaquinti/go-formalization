import GoLean.Math.Big.DivRecursiveStep
import GoDiff.Math.Bits.Tuple

open GoLean.Math.Big.DivRecursiveStep

def main : IO Unit := runTuple fun row => do
  let [width, threshold, words, dividend, divisor, destination] := row
    | throw (IO.userError "expected two profile values, quotient width, operands and destination")
  let got := divRecursiveStep width.toNat threshold.toNat words.toNat
    dividend.toNat divisor.toNat destination.toNat
  return s!"{got.quotientStorage}|{got.remainderStorage}"
