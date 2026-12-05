import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Base64.Lengths

open GoLean.Encoding.Base64

private def render (w : Nat) (n pad : Int) : String :=
  let word := BitVec.ofInt w n
  let padding := BitVec.ofInt 32 pad
  s!"{(encodedLen word padding).toInt} {(decodedLen word padding).toInt} {(encodingDecodedLen word padding).toInt}"

def main : IO Unit := runTuple fun row => do
  let [width, n, pad] := row | throw (IO.userError "expected int width, length and pad")
  if width == 32 || width == 64 then return render width.toNat n pad
  else throw (IO.userError "unsupported Go int width")
