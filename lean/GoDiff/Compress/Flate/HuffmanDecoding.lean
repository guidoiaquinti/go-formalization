import GoLean.Compress.Flate.HuffmanDecoding
import GoDiff.Math.Bits.Tuple

open GoLean.Compress.Flate
open GoLean.Compress.Flate.HuffmanDecoding

private def nums (values : List Nat) : String := String.intercalate "," (values.map toString)

private def sparse (values : Array Nat) : String :=
  String.intercalate "," (values.toList.zipIdx.filterMap fun (value,index) =>
    if value == 0 then none else some s!"{index}={value}")

private def table (d : Decoder) : String :=
  s!"{d.minimum},{d.linkMask};{sparse d.chunks};{String.intercalate ":" (d.links.toList.map (fun l => toString l.size ++ "," ++ sparse l))}"

private def readState (r : Read) : String :=
  let b := r.state
  s!"{r.result},{r.symbol},{b.bits.toNat},{b.width},{b.offset},{b.stored},{b.attempts};{nums b.pending}"

private def before (mode : Nat) : Decoder :=
  if mode == 0 then {}
  else ⟨if mode == 1 then 7 else 0,
    ((Array.replicate 512 0).set! 1 71).set! 511 195, #[#[171,172]], 1⟩

def main : IO Unit := runTuple fun row => do
  if row == [0] then
    let (ready,d) := fixedHuffmanDecoderInit false {}
    let (_,d2) := fixedHuffmanDecoderInit ready d
    return table d ++ "|" ++ table d2
  let _ :: mode :: failure :: bits :: width :: offset :: sticky :: count :: raw :=
    row | throw (IO.userError "expected Huffman decode row")
  let counts := (raw.take count.toNat).map Int.toNat
  let pending := (raw.drop count.toNat).map Int.toNat
  let reader : Buffer := ⟨← wordInput 32 bits,width.toNat,offset.toNat,pending,
    if failure == 1 then .eof else .other 2, sticky.toNat,0⟩
  let (valid,changed) := init (before mode.toNat) counts
  let h := if mode == 0 then changed else (init {} counts).2
  return s!"{valid};{table changed}|{readState (moreBits reader)}|{readState (huffSym h reader)}"
