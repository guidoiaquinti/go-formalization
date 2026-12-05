import GoDiff.Math.Bits.Tuple
import GoLean.Image.PointArithmetic

open GoLean.Image

def main : IO Unit := runTuple fun row => do
  let [width, x, y, qx, qy, k] := row | throw (IO.userError "expected point operands")
  let p := pt x y
  let q := pt qx qy
  let render (v : Point) := s!"{v.x} {v.y}"
  let divResult := ((pointDiv width.toNat p k).map render).getD "panic"
  return s!"{render p} | {render (pointAdd width.toNat p q)} | {render (pointSub width.toNat p q)} | {render (pointMul width.toNat p k)} | {divResult}"
