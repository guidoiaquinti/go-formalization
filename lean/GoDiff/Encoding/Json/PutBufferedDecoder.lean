import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.PutBufferedDecoder

def main : IO Unit := runTuple fun row => do
  let [exported, mode, reader, offset] := row | throw (IO.userError "expected mode, reader and offset")
  let buffer := if mode == 1 then none else some (List.replicate (mode.toNat - 2) 42)
  let state := if mode == 0 then none else some ⟨buffer, reader.toNat, offset⟩
  let put := if exported == 0 then GoLean.Encoding.Json.putBufferedDecoder
    else GoLean.Encoding.Json.exportPutBufferedDecoder
  return match put state with
    | .error _ => "panic"
    | .ok s => s!"{s.buffer.isNone} {s.reader} {s.offset}"
