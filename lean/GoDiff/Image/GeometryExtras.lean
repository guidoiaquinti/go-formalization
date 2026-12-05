import GoDiff.Math.Bits.Tuple
import GoLean.Image.GeometryExtras

open GoLean.Image

def main : IO Unit := runTuple fun row => do
  let [width, x, y, x0, y0, x1, y1] := row | throw (IO.userError "expected point and rectangle")
  let p := pt x y
  let r : Rectangle := ⟨pt x0 y0, pt x1 y1⟩
  let result := ((pointMod width.toNat p r).map pointString).getD "panic"
  return s!"{pointString p} | {rectangleString r} | {result}"
