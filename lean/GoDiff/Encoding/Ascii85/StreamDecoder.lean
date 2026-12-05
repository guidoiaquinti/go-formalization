import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Ascii85.StreamDecoder

open GoLean.Encoding.Ascii85

private def stream (chunk terminal : Nat) (source : List Nat × Nat) (request : Nat) :
    List Nat × Nat × (List Nat × Nat) :=
  let amount := min request chunk
  let bytes := source.1.take amount
  let rest := source.1.drop amount
  (bytes,if rest.isEmpty then terminal else 0,rest,source.2+1)

private def render (bytes : List Nat) : String :=
  String.intercalate " " (toString bytes.length :: bytes.map toString)

def main : IO Unit := runTuple fun row => do
  let chunk :: terminal :: size :: bytes := row
    | throw (IO.userError "expected chunk size, terminal error, destination size and bytes")
  let bytes := bytes.map Int.toNat
  let callback := stream chunk.toNat terminal.toNat
  let budget := bytes.length*2+4
  let mut state := newDecoder
  let mut source := (bytes,0)
  let mut rows := []
  for capacity in [size.toNat, 0, size.toNat+1, size.toNat] do
    let (next,rest,count,error,destination) :=
      decoderRead callback budget state source (List.replicate capacity 165)
    state := next
    source := rest
    rows := rows ++ [s!"{count} {error} {source.2} {state.readError} {state.error} {render state.input} / {render state.output} / {render destination}"]
  return String.intercalate " | " rows
