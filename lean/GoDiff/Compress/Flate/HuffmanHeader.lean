import GoLean.Compress.Flate.HuffmanHeader
import GoDiff.Math.Bits.Tuple

open GoLean.Compress.Flate
open GoLean.Compress.Flate.HuffmanDecoding
open GoLean.Compress.Flate.HuffmanHeader

private def nums (values : List Nat) : String := String.intercalate "," (values.map toString)

private def sparse (values : Array Nat) : String :=
  String.intercalate "," (values.toList.zipIdx.filterMap fun (value,index) =>
    if value == 0 then none else some s!"{index}={value}")

private def table (d : Decoder) : String :=
  s!"{d.minimum},{d.linkMask};{sparse d.chunks};{String.intercalate ":" (d.links.toList.map (fun l => toString l.size ++ "," ++ sparse l))}"

def main : IO Unit := runTuple fun row => do
  let prior :: failure :: bits :: width :: offset :: sticky :: raw := row
    | throw (IO.userError "expected Huffman header row")
  let pending := raw.map Int.toNat
  let input : Buffer := ⟨← wordInput 32 bits,width.toNat,offset.toNat,pending,
    if failure == 1 then .eof else .other 2, sticky.toNat,0⟩
  let decoder := if prior != 0 then (init {} [1,1]).2 else {}
  let state : State := ⟨input,Array.replicate 316 11,Array.replicate 19 5,decoder,decoder⟩
  let result := readHuffman state
  let changed := result.state
  let b := changed.input
  let trace := [result.error,b.bits.toNat,b.width,b.offset,b.stored,b.attempts]
  return String.intercalate "|" [nums trace, nums b.pending, nums changed.lengths.toList,
    nums changed.codeLengths.toList, table changed.literal, table changed.distance]
