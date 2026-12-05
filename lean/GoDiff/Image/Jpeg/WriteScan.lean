import GoDiff.Math.Bits.Tuple
import GoLean.Image.Jpeg.WriteScan

open GoLean.Image.Jpeg

private def hex (data : List Nat) : String :=
  let digits := "0123456789abcdef".toList.toArray
  String.ofList (data.flatMap fun byte => [digits[byte/16]!, digits[byte%16]!])

def main : IO Unit := runTuple fun row => do
  let [mode, seed, width, height, quality, failure, prefailed] := row.map Int.toNat
    | throw (IO.userError "expected JPEG scan input")
  let plane := fun n bias => ((List.range n).map fun i => (seed + 17*i + bias) % 256).toArray
  let source := if mode == 0 then ScanSource.gray (plane (width*height) 0)
    else if mode == 2 then
      let cstride := (width+4)/2 - 3/2
      let y := plane (width*height) 0
      let cb := plane (width*height+8) 1
      let cr := plane (width*height+8) 2
      .color (fun g => yCbCrToYCbCr g 3 5 2 2 cstride y cb cr)
    else
      let data := plane (4*width*height) 0
      if mode == 1 then .color (fun g => rgbaToYCbCr g (4*width) data)
      else .color (fun g => toYCbCr g fun x y =>
        let i := 4*(y*width+x)
        (data[i]!,data[i+1]!,data[i+2]!))
  let quant := fun bias => ((List.range 64).map fun i => 1 + (quality + 19*i + bias) % 255).toArray
  let out := writeSOS { failure, err := prefailed == 1 } source width height (quant 0) (quant 1)
  return s!"{out.err}|{out.attempts}|{out.bits.toNat}|{out.buffered}|{hex out.bytes}"
