import GoDiff.Math.Bits.Tuple
import GoLean.Image.Jpeg.DecodeHuffman

open GoLean.Image.Jpeg

private def tableFor (shape : Nat) : DecoderHuffman :=
  if shape == 0 then { size := 0 }
  else
    let counts := (List.range 16).map fun i =>
      if shape == 1 then (if i == 0 then 1 else 0)
      else if shape == 2 then (if i == 1 || i == 8 then 1 else 0)
      else if i == 15 then 1 else 0
    let bytes := 0 :: (counts ++ (if shape == 2 then [42,217] else [42]))
    let initial : HuffmanTables :=
      ⟨⟨⟨#[],0,0,bytes⟩,0,0,0⟩,Array.replicate 128 0,Array.replicate 8 {},false⟩
    (processDHT initial bytes.length).2.tables[0]!

private def testTables := ((List.range 4).map tableFor).toArray

def main : IO Unit := runTuple fun row => do
  let shape :: a :: n :: buffered :: bytes := row.map Int.toNat
    | throw (IO.userError "expected JPEG Huffman decode input")
  let input : ByteInput := ⟨(bytes.take buffered).toArray,0,0,bytes.drop buffered⟩
  let mask : UInt32 := if n == 0 then 0 else (2^(n-1) : Nat).toUInt32
  let (result,next) := decodeHuffman testTables[shape]! ⟨input,a.toUInt32,n,mask⟩
  let (code,value) := match result with
    | .ok v => (0,v)
    | .error .uninitialized => (1,0)
    | .error .badCode => (2,0)
    | .error (.input .shortInput) => (3,0)
    | .error (.input .missingStuffing) => (4,0)
    | .error (.input .unreadBuffer) => (5,0)
  return String.intercalate " " <|
    [code,value,next.accumulator.toNat,next.count,next.mask.toNat,next.input.cursor,
     next.input.unreadable,next.input.buffer.size,next.input.remaining.length].map toString ++
    next.input.buffer.toList.map toString
