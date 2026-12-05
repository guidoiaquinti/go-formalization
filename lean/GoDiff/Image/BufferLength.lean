import GoDiff.Math.Bits.Tuple
import GoLean.Image.BufferLength

open GoLean.Image

def main : IO Unit := runTuple fun row => do
  let [width, x, y, z, x0, y0, x1, y1] := row | throw (IO.userError "expected dimensions and arithmetic operands")
  let r : Rectangle := ⟨pt x0 y0, pt x1 y1⟩
  let size := ((pixelBufferLength width.toNat x r).map toString).getD "panic"
  return s!"{add2NonNeg width.toNat x y} {mul3NonNeg width.toNat x y z} {size}"
