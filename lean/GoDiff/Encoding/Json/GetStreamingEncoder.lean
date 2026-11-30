import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.GetStreamingEncoder

def main : IO Unit := runTuple fun row => do
  let [entry, writer, hit, capacity, mode] := row | throw (IO.userError "expected five fields")
  let borrowedID := if hit == 1 then 1 else 3
  let streamingID := if hit == 1 then 2 else 4
  let retained := if hit == 1 then capacity.toNat else 0
  let available := if writer == 2 then some 29 else none
  let colon := if mode == 2 then some false else none
  let get := if entry == 0 then GoLean.Encoding.Json.getStreamingEncoder
    else GoLean.Encoding.Json.exportGetStreamingEncoder
  let (id, e) := get writer.toNat borrowedID streamingID
    retained (writer == 2 || writer == 3) available (mode != 0) colon
  return s!"{id} {e.writer} {e.capacity} {e.offset} {e.depth} {e.multiline} {e.colonSpace}"
