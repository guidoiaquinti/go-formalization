import GoDiff.Math.Bits.Tuple
import GoLean.Image.DrawYCbCr

open GoLean.Image

def main : IO Unit := runTuple fun row => do
  let [ratio, sx, sy, dx, dy, x, y, w, h, ox, oy, a, b, c] := row
    | throw (IO.userError "expected ratio, origins, rectangle and plane values")
  let header : YCbCrHeader := ⟨rect sx sy (sx+5) (sy+5), ratio, 7, 8⟩
  let area := rect (dx+x) (dy+y) (dx+x+w) (dy+y+h)
  let pixels := (List.range 4).flatMap fun j =>
    (List.range 4).map fun i => (pt (dx+Int.ofNat i) (dy+Int.ofNat j), (23,23,23,23))
  let value := fun salt step i => BitVec.ofInt 8 (salt + step * Int.ofNat i)
  let (ok, result) := drawYCbCr header area (pt (sx+ox) (sy+oy))
    (value a 11) (value b 17) (value c 29) pixels
  let channels := result.flatMap fun (_, r, g, b, a) => [r,g,b,a]
  return toString ok ++ " " ++ String.intercalate " " (channels.map toString)
