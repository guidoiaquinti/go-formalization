import GoDiff.Math.Bits.Tuple
import GoLean.Image.Jpeg.ProgressiveImage

open GoLean.Image.Jpeg

private def hex (data : List Nat) : String :=
  let digits := "0123456789abcdef".toList.toArray
  String.ofList (data.flatMap fun byte => [digits[byte/16]!, digits[byte%16]!])

def main : IO Unit := runTuple fun row => do
  let [n,w,h,maxH,maxV,layout,mask,flex,seed] := row.map Int.toNat
    | throw (IO.userError "expected progressive JPEG geometry")
  let mx := (w+8*maxH-1)/(8*maxH)
  let my := (h+8*maxV-1)/(8*maxV)
  let components := (List.range n).map fun i =>
    let hc := if i == 0 || !layout.testBit i then maxH else 1
    let vc := if i == 0 || !layout.testBit i then maxV else 1
    let eh := if flex == 1 then maxH/hc else 1
    let ev := if flex == 1 then maxV/vc else 1
    let stride := 8*mx*hc*eh+3
    let quant := ((List.range 64).map fun j => BitVec.ofNat 32 (1+(seed+17*j+i)%255)).toArray
    let blocks := ((List.range (mx*my*hc*vc)).map fun k =>
      ((List.range 64).map fun j =>
        BitVec.ofInt 32 (Int.ofNat ((seed + i*107 + k*19 + j*71) % 2048) - 1024)).toArray).toArray
    ProgressiveComponent.mk hc vc stride eh ev quant (if mask.testBit i then some blocks else none)
  let patches := reconstructProgressiveImage w h maxH maxV components
  return String.intercalate ";" <| "_" :: patches.map fun step =>
    let p := step.patch
    let coeff := String.intercalate "," (p.coefficients.toList.map (fun v => toString v.toInt))
    s!"{step.component}:{step.coefficientIndex}:{p.origin}:{p.width}:{hex p.pixels}:{coeff}"
