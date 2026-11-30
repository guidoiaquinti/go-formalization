import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.PutStreamingDecoder

def main : IO Unit := runTuple fun row => do
  let [entry, reader, capacity] := row | throw (IO.userError "expected entry, reader and capacity")
  let decoder := if reader < 0 then none
    else some (reader == 2 || reader == 3, if capacity < 0 then none else some capacity.toNat)
  let put := if entry == 0 then GoLean.Encoding.Json.putStreamingDecoder
    else GoLean.Encoding.Json.exportPutStreamingDecoder
  return match put decoder with
    | .error _ => "panic"
    | .ok s =>
      let capacity := s.bufferCapacity.map Int.ofNat |>.getD (-1)
      s!"{s.bytesBufferPool} {capacity} {s.readerPresent}"
