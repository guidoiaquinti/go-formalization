import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Base64.StreamDecoder

open GoLean.Encoding.Base64

private def stream (chunk terminal : Nat) :
    Nat → (List Nat × Nat) → Nat → List Nat × Nat × (List Nat × Nat)
  | 0, (source,calls), _ => ([], terminal, source, calls)
  | fuel+1, (source,calls), request =>
    let amount := min request chunk
    let bytes := source.take amount
    let rest := source.drop amount
    let filtered := bytes.filter fun b => b != 10 && b != 13
    let error := if rest.isEmpty then terminal else 0
    if !bytes.isEmpty && filtered.isEmpty then stream chunk terminal fuel (rest,calls+1) request
    else (filtered,error,rest,calls+1)

private def render (bytes : List Nat) : String :=
  String.intercalate " " (toString bytes.length :: bytes.map toString)

def main : IO Unit := runTuple fun row => do
  let wide :: raw :: chunk :: terminal :: size :: bytes := row
    | throw (IO.userError "expected width, raw flag, chunk, error, destination size and bytes")
  let alphabet := "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/".toList.map Char.toNat
  let enc : Decoding := ⟨fun b => alphabet.idxOf? b, if raw == 0 then some 61 else none, false⟩
  let bytes := bytes.map Int.toNat
  let budget := bytes.length+2
  let callback := stream chunk.toNat terminal.toNat budget
  let mut state := newDecoder
  let mut source := (bytes, 0)
  let mut rows := []
  for capacity in [size.toNat, 0, size.toNat+1, size.toNat] do
    let (next, rest, count, error, destination) :=
      decoderRead enc (wide != 0) callback budget state source (List.replicate capacity 165)
    state := next
    source := rest
    rows := rows ++ [s!"{count} {error} {source.2} {state.readError} {state.error} {render state.input} / {render state.output} / {render destination}"]
  return String.intercalate " | " rows
