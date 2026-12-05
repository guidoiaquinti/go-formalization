import GoDiff.Math.Bits.Tuple
import GoLean.Image.Jpeg.Refine

open GoLean.Image.Jpeg

private def byteCode : ByteError → Nat
  | .shortInput => 1
  | .missingStuffing => 2
  | .unreadBuffer => 3

private def errorCode : RefineError → Nat
  | .input e | .huffman (.input e) => byteCode e
  | .huffman .uninitialized => 4
  | .huffman .badCode => 5
  | .unexpectedCode => 6
  | .excessCoefficients => 7
  | .invalidDC => 8

def main : IO Unit := runTuple fun row => do
  let mode :: zig :: stop :: nz :: delta :: eob :: symbol :: seed :: a :: n :: data := row
    | throw (IO.userError "expected JPEG coefficient refinement inputs")
  let h : DecoderHuffman :=
    { size := 1, lookup := Array.replicate 128 (256*symbol.toNat+2) ++ Array.replicate 128 0,
      values := #[symbol.toNat], ranges := (0,0,0) :: List.replicate 15 (-1,-1,-1) }
  let block := ((List.range 64).map fun i =>
    BitVec.ofInt 32 (if (seed.toNat+i)%3 == 0 then 0 else (seed+Int.ofNat (17*i))%255-127)).toArray
  let input : ByteInput := ⟨#[],0,0,data.map Int.toNat⟩
  let count := n.toNat
  let mask : UInt32 := if count == 0 then 0 else (2^(count-1) : Nat).toUInt32
  let s : Refinement := ⟨⟨input,a.toNat.toUInt32,count,mask⟩,block,eob.toNat⟩
  let (code,pos,next) := if mode == 0 then
      let (result,out) := refineNonZeroes s zig.toNat stop.toNat nz (BitVec.ofInt 32 delta)
      match result with
      | .ok pos => (0,pos,out)
      | .error e => (byteCode e,0,out)
    else
      let (err,out) := refine h s zig.toNat stop.toNat (BitVec.ofInt 32 delta)
      ((err.map errorCode).getD 0,0,out)
  return String.intercalate " " <|
    [code,pos,next.eob,next.bits.accumulator.toNat,next.bits.count,next.bits.mask.toNat,
     next.bits.input.cursor,next.bits.input.unreadable,next.bits.input.buffer.size,
     next.bits.input.remaining.length].map toString ++
    next.block.toList.map (fun v => toString v.toInt)
