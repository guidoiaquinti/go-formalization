import GoLean.Math.Big.Montgomery
import GoDiff.Math.Bits.Tuple

def main : IO Unit := runTuple fun row => do
  let [width, words, x, y, m, k] := row
    | throw (IO.userError "expected word width, word count, two operands, modulus and multiplier")
  return toString
    (GoLean.Math.Big.Montgomery.montgomery width.toNat words.toNat x.toNat y.toNat m.toNat k.toNat)
