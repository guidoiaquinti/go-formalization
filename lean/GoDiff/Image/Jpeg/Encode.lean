import GoDiff.Math.Bits.Tuple
import GoLean.Image.Jpeg.Encode

open GoLean.Image.Jpeg

private def hex (data : List Nat) : String :=
  let digits := "0123456789abcdef".toList.toArray
  String.ofList (data.flatMap fun byte => [digits[byte/16]!, digits[byte%16]!])

def main : IO Unit := runTuple fun row => do
  let [mode, seed, width, height, quality, failure, defaultQuality, direct] := row
    | throw (IO.userError "expected JPEG scan input")
  let width := width.toNat
  let height := height.toNat
  let seed := seed.toNat
  if width ≥ 65536 || height ≥ 65536 then return "large"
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
  let option := if defaultQuality == 1 then none else some quality
  match encode { failure := failure.toNat } source width height option with
  | none => return "large"
  | some out =>
    let attempts := if direct == 1 then out.attempts else 0
    return s!"{out.err}|{attempts}|{hex out.bytes}"
