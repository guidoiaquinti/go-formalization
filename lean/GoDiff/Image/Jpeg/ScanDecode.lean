import GoDiff.Math.Bits.Tuple
import GoLean.Image.Jpeg.ScanDecode

open GoLean.Image.Jpeg

private def hex (data : List Nat) : String :=
  let digits := "0123456789abcdef".toList.toArray
  String.ofList (data.flatMap fun byte => [digits[byte/16]!, digits[byte%16]!])

private def byteCode : ByteError → Nat
  | .shortInput => 13
  | .missingStuffing => 14
  | .unreadBuffer => 15

private def huffmanCode : HuffmanError → Nat
  | .input e => byteCode e
  | .uninitialized => 16
  | .badCode => 17

private def entropyCode : ScanEntropyError → Nat
  | .huffman e => huffmanCode e
  | .input e => byteCode e
  | .excessiveDC => 18
  | .refine (.input e) => byteCode e
  | .refine (.huffman e) => huffmanCode e
  | .refine .unexpectedCode => 19
  | .refine .excessCoefficients => 20
  | .refine .invalidDC => 21

private def code : ScanError → Nat
  | .header e => e
  | .entropy e => entropyCode e
  | .restart .badMarker => 22
  | .restart (.input .shortInput) => 3
  | .restart (.input e) => byteCode e

private def table (symbol : Nat) : DecoderHuffman :=
  { size := 1, lookup := Array.replicate 128 (256*symbol+2) ++ Array.replicate 128 0,
    values := #[symbol], ranges := (0,0,0) :: List.replicate 15 (-1,-1,-1) }

private def renderPlanes (s : ScanDecodeState) : String :=
  match s.layout with
  | none => "-"
  | some l =>
    let sizes := #[l.yLength,l.cLength,l.cLength,l.blackLength]
    let strides := #[l.yStride,l.cStride,l.cStride,l.blackStride]
    let planes := s.patches.reverse.foldl (fun (planes : Array (Array Nat)) entry =>
      let patch := entry.patch
      let i := entry.component
      let dst := patch.pixels.zipIdx.foldl (fun (out : Array Nat) (v,j) =>
        out.set! (patch.origin + j/patch.width*strides[i]! + j%patch.width) v) planes[i]!
      planes.set! i dst) (sizes.map fun n => Array.replicate n 0)
    String.intercalate ":" (planes.toList.map (fun p => hex p.toList))

def main : IO Unit := runTuple fun row => do
  let length :: n :: w :: h :: progressive :: baseline :: interval :: dc :: ac :: bytes := row.map Int.toNat
    | throw (IO.userError "expected JPEG scan decode input")
  let frame : FrameHeader := ⟨⟨⟨#[],0,0,bytes⟩,0,0,0⟩,Array.replicate 128 0,n,w,h,1,1,
    ((List.range 4).map fun i => FrameComponent.mk (i+1) 0 1 1 1 1).toArray⟩
  let huffman := Array.replicate 4 (table dc) ++ Array.replicate 4 (table ac)
  let quant := Array.replicate 4 (Array.replicate 64 1)
  let (err,next) := processSOS ⟨frame,baseline == 1,progressive == 1,interval,0,huffman,
                               quant,none,Array.replicate 4 none,[]⟩ length
  let bits := next.frame.bits
  let state := [((err.map code).getD 0),next.eob,bits.accumulator.toNat,bits.count,bits.mask.toNat,
    bits.input.cursor,bits.input.unreadable,bits.input.buffer.size,bits.input.remaining.length]
  let saved := next.saved.toList.map fun blocks =>
    match blocks with
    | none => "-"
    | some blocks => String.intercalate "," (blocks.toList.flatMap (fun b => b.toList.map (fun v => toString v.toInt)))
  return String.intercalate "|" (state.map toString ++
    [hex next.frame.scratch.toList,renderPlanes next] ++ saved)
