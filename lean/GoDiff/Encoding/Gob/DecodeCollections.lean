import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Gob.DecodeCollections

open GoLean.Encoding.Gob

def main : IO Unit := runTuple fun row => do
  match row with
  | 0 :: capacity :: wasNil :: bytes =>
    let some r := decoderDecodeSlice (bytes.map Int.toNat) capacity.toNat (wasNil == 1) |
      throw (IO.userError "incomplete canonical slice")
    return s!"{r.capacity}:{r.isNil}:{r.remaining}:" ++ String.intercalate "," (r.values.map toString)
  | 1 :: mode :: bytes =>
    let prior := if mode == 0 then [] else [(-1,34),(0,56)]
    let some (entries, remaining) := decoderDecodeMap (bytes.map Int.toNat) prior |
      throw (IO.userError "incomplete canonical map")
    return s!"false:{remaining}:" ++ String.intercalate "," (entries.map fun (k,v) => s!"{k}={v}")
  | _ => throw (IO.userError "incomplete collection profile")
