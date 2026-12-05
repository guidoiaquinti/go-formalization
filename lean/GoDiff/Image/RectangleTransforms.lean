import GoDiff.Math.Bits.Tuple
import GoLean.Image.RectangleTransforms

open GoLean.Image

def main : IO Unit := runTuple fun row => do
  let [width, x0, y0, x1, y1, px, py, inset] := row | throw (IO.userError "expected rectangle transform profile")
  let r : Rectangle := ⟨pt x0 y0, pt x1 y1⟩
  let p := pt px py
  let render (value : Rectangle) :=
    s!"{value.lower.x} {value.lower.y} {value.upper.x} {value.upper.y}"
  let color := match rectangleAt r px py with
    | .opaque => "opaque"
    | .transparent => "transparent"
  let (red, green, blue, alpha) := rectangleRGBA64At r px py
  return s!"{render (rectangleAdd width.toNat r p)} | {render (rectangleSub width.toNat r p)} | {render (rectangleInset width.toNat r inset)} | {color} {red} {green} {blue} {alpha} | {render (rectangleBounds r)} {rectangleColorModel r}"
