import GoDiff.Math.Bits.Tuple
import GoLean.Image.Jpeg.DCTMath

open GoLean.Image.Jpeg

def main : IO Unit := runTuple fun row => do
  let [x0,x1,cosine,sine,x,bits] := row | throw (IO.userError "expected JPEG DCT inputs")
  let (a,b) := dctBox (BitVec.ofInt 32 x0) (BitVec.ofInt 32 x1)
    (BitVec.ofInt 32 cosine) (BitVec.ofInt 32 sine)
  let rounded := (c (BitVec.ofInt 64 x) bits).map (fun v => toString v.toInt)
  return s!"{a.toInt} {b.toInt} {rounded.getD "panic"}"
