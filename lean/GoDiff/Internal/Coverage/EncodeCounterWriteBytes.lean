import GoDiff.Math.Bits.Tuple
import GoLean.Internal.Coverage.EncodeCounterWriteBytes

open GoLean.Bufio
open GoLean.Internal.Coverage.EncodeCounter

private def calls (state : SmallWriter) : String :=
  let chunks := state.calls.map fun (_, chunk) =>
    "[" ++ String.intercalate "," (chunk.map toString) ++ "]"
  ":" ++ String.join chunks

def main : IO Unit := runTuple fun row => do
  let size :: buffered :: sticky :: length :: plans := row
    | throw (IO.userError "expected buffer state and sink responses")
  let initial : SmallWriter := ⟨size.toNat, List.range buffered.toNat, sticky.toNat,
    plans.map Int.toNat, false, []⟩
  let input := (List.range length.toNat).map (· + 128)
  let (next, status) := writeBytes initial input
  let flushed := writerFlush next
  return s!"{status},{next.data.length}{calls next} {flushed.error},{flushed.data.length}{calls flushed}"
