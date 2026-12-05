import GoLean.Image.Jpeg.InverseDCT
import GoLean.Image.Jpeg.WriteBlock

namespace GoLean.Image.Jpeg

structure BlockDestination where
  blockX : Nat
  blockY : Nat
  stride : Nat
  expandH : Nat
  expandV : Nat

structure ReconstructedBlock where
  coefficients : Array (BitVec 32)
  origin : Nat
  width : Nat
  pixels : List Nat

/-- Go 1.27.0 image/jpeg/scan.go:476–531. Return the transformed
coefficients and the rectangular patch written to the selected plane.
Expansion factors are one for the regular path. -/
def reconstructBlock (block quant : Array (BitVec 32)) (dst : BlockDestination) :
    ReconstructedBlock :=
  let dequantized := (List.range 64).foldl (fun out zig =>
    let i := unzig[zig]!
    out.set! i (out[i]! * quant[zig]!)) block
  let coefficients := idct dequantized
  let width := 8 * dst.expandH
  let origin := 8 * (dst.blockY * dst.expandV * dst.stride + dst.blockX * dst.expandH)
  let pixels := (List.range (8*dst.expandV)).flatMap fun y =>
    (List.range width).map fun x =>
      let point := y / dst.expandV * 8 + x / dst.expandH
      (min 255 (max 0 (coefficients[point]! + 128).toInt)).toNat
  ⟨coefficients,origin,width,pixels⟩

set_option maxRecDepth 8192 in
theorem reconstructBlock_zeroHead :
    (reconstructBlock (Array.replicate 64 0) (Array.replicate 64 1)
      ⟨0,0,8,1,1⟩).pixels.head? = some 128 := by decide +kernel

end GoLean.Image.Jpeg
