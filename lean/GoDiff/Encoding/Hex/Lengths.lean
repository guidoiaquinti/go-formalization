import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Hex.Lengths

open GoLean.Encoding.Hex

def main : IO Unit := runTuple fun row => do
  let [width, n] := row | throw (IO.userError "expected word width and signed operand")
  return s!"{encodedLen width.toNat n} {decodedLen n}"
