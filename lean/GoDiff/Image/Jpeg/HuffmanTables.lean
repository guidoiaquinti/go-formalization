import GoDiff.Math.Bits.Tuple
import GoLean.Image.Jpeg.HuffmanTables

open GoLean.Image.Jpeg

private def hex (data : List Nat) : String :=
  let digits := "0123456789abcdef".toList.toArray
  String.ofList (data.flatMap fun byte => [digits[byte/16]!, digits[byte%16]!])

private def render (h : DecoderHuffman) : String :=
  if h.size == -1 then "-"
  else
    let lut := hex (h.lookup.toList.flatMap fun x => [x/256,x%256])
    let ranges := String.intercalate "," (h.ranges.flatMap fun (lo,hi,i) => [toString lo,toString hi,toString i])
    s!"{h.size}:{lut}:{hex h.values.toList}:{ranges}"

def main : IO Unit := runTuple fun row => do
  let [length,size,header,shape,seed,baseline] := row.map Int.toNat
    | throw (IO.userError "expected JPEG Huffman table input")
  let counts := (List.range 16).map fun i =>
    if shape == 0 then 0 else if shape == 1 then (if i < 2 then 255 else 0)
    else if shape == 18 then (if i == 1 then 1 else if i == 2 || i == 8 then 2 else 0)
    else if shape == 19 then (if i == 5 then 16 else 0)
    else if i == shape % 16 then 1 + seed % 2 else 0
  let payload := (List.range 16).map fun i => (seed+17*i)%256
  let input : ByteInput := ⟨#[],0,0,(header :: (counts ++ payload)).take size⟩
  let table : DecoderHuffman := {}
  let (code,next) := processDHT ⟨⟨input,0,0,0⟩,Array.replicate 128 165,Array.replicate 8 table,baseline == 1⟩ length
  let input := next.bits.input
  return s!"{code}|{input.cursor}|{input.buffer.size}|{input.remaining.length}|{hex next.scratch.toList}|{String.intercalate "|" (next.tables.toList.map render)}"
