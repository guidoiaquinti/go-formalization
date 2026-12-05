import GoDiff.Math.Bits.Tuple
import GoLean.Image.RectangleRelations

open GoLean.Image

def main : IO Unit := runTuple fun row => do
  let [x0, y0, x1, y1, u0, v0, u1, v1] := row | throw (IO.userError "expected two rectangles")
  let r : Rectangle := ⟨pt x0 y0, pt x1 y1⟩
  let s : Rectangle := ⟨pt u0 v0, pt u1 v1⟩
  let render (value : Rectangle) :=
    s!"{value.lower.x} {value.lower.y} {value.upper.x} {value.upper.y}"
  return s!"{pointEq r.lower s.lower} {pointIn r.lower s} {rectangleEq r s} {rectangleIn r s} {rectangleOverlaps r s} | {render (rectangleIntersect r s)} | {render (rectangleUnion r s)}"
