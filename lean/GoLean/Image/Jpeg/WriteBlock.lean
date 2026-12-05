import GoLean.Image.Jpeg.ForwardDCT
import GoLean.Image.Jpeg.BlockInput
import GoLean.Image.Jpeg.HuffmanOutput

namespace GoLean.Image.Jpeg

def unzig : Array Nat := #[
  0,1,8,16,9,2,3,10,17,24,32,25,18,11,4,5,
  12,19,26,33,40,48,41,34,27,20,13,6,7,14,21,28,
  35,42,49,56,57,50,43,36,29,22,15,23,30,37,44,51,
  58,59,52,45,38,31,39,46,53,60,61,54,47,55,62,63]

private def writeZeroRuns (s : MarkerWriter) (h run : Nat) : MarkerWriter :=
  (List.range (run / 16)).foldl (fun out _ => emitHuff out h 240) s

/-- Go 1.27.0 image/jpeg/writer.go:362–386. Quantizers are positive, the
input samples are byte-valued, and the previous DC is in the encoder range. -/
def writeBlock (s : MarkerWriter) (block : Array (BitVec 32)) (quant : Array Nat)
    (table : Nat) (previous : Int) : MarkerWriter × Int × Array (BitVec 32) :=
  let coeff := fdct block
  let value := fun zig => div coeff[unzig[zig]!]!.toInt (8 * Int.ofNat quant[zig]!)
  let dc := value 0
  let start := emitHuffRLE s (2*table) 0 (dc - previous)
  let h := 2*table + 1
  let (out, run) := (List.range 63).foldl (fun (out,run) i =>
    let ac := value (i+1)
    if ac == 0 then (out,run+1)
    else (emitHuffRLE (writeZeroRuns out h run) h (run % 16) ac, 0)) (start,0)
  (if run > 0 then emitHuff out h 0 else out, dc, coeff)

set_option maxRecDepth 8192 in
theorem writeBlock_neutralDC :
    (writeBlock {} (Array.replicate 64 128) (Array.replicate 64 1) 0 0).2.1 = 0 := by
  decide +kernel

end GoLean.Image.Jpeg
