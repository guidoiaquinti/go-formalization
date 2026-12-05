import GoDiff.Math.Bits.Tuple
import GoLean.Image.Rectangle

open GoLean.Image

def main : IO Unit := runTuple fun row => do
  let [width, x0, y0, x1, y1] := row | throw (IO.userError "expected rectangle endpoints")
  let r : Rectangle := ⟨pt x0 y0, pt x1 y1⟩
  let render (value : Rectangle) :=
    s!"{value.lower.x} {value.lower.y} {value.upper.x} {value.upper.y}"
  let size := rectangleSize width.toNat r
  return s!"{render (rect x0 y0 x1 y1)} | {render (rectangleCanon r)} | {rectangleDx width.toNat r} {rectangleDy width.toNat r} | {size.x} {size.y} | {rectangleEmpty r}"
