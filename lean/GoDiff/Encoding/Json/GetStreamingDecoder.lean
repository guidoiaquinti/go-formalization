import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.GetStreamingDecoder

def main : IO Unit := runTuple fun row => do
  let entry :: reader :: hit :: capacity :: changes := row | throw (IO.userError "missing decoder inputs")
  let borrowed := if hit == 1 then 1 else 3
  let streaming := if hit == 1 then 2 else 4
  let storage := if hit == 0 || capacity < 0 then none else some capacity.toNat
  let updates := changes.map fun c => (decide (c ≥ 2), c % 2 == 1)
  let get := if entry == 0 then GoLean.Encoding.Json.getStreamingDecoder
    else GoLean.Encoding.Json.exportGetStreamingDecoder
  let (id, cap, d) := get reader.toNat
    (reader == 2 || reader == 3) ⟨borrowed, storage⟩ ⟨streaming, storage⟩ updates
  let cap := (cap.map Int.ofNat).getD (-1)
  return s!"{id} {cap} {d.reader} {d.unread.length} {d.offset} {d.depth} {d.allowDuplicateNames} {d.allowInvalidUTF8}"
