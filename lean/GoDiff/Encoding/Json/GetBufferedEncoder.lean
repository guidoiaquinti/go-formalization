import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.GetBufferedEncoder

def main : IO Unit := runTuple fun row => do
  let [entry, capacity, previous, mode] := row | throw (IO.userError "expected four fields")
  let buffer := if capacity < 0 then none else some capacity.toNat
  let colon := if mode == 2 then some false else none
  let get := if entry == 0 then GoLean.Encoding.Json.getBufferedEncoder
    else GoLean.Encoding.Json.exportGetBufferedEncoder
  let e := get buffer previous.toNat (mode != 0) colon
  return s!"{e.capacity} {e.writer} {e.offset} {e.depth} {e.multiline} {e.colonSpace}"
