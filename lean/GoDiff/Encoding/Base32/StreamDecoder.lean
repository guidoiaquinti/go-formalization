import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Base32.StreamDecoder

open GoLean.Encoding.Base32

private def stream (chunk terminal : Nat) (filter : Bool) :
    Nat → (List Nat × Nat) → Nat → List Nat × Nat × (List Nat × Nat)
  | 0, (source,calls), _ => ([],terminal,source,calls)
  | fuel+1, (source,calls), request =>
    let amount := min request chunk
    let bytes := source.take amount
    let rest := source.drop amount
    let error := if rest.isEmpty then terminal else if request == 0 then 1000 else 0
    let kept := if filter then stripNewlines bytes else bytes
    if !bytes.isEmpty && kept.isEmpty && error == 0 then
      stream chunk terminal filter fuel (rest,calls+1) request
    else (kept,error,rest,calls+1)

private def render (bytes : List Nat) : String :=
  String.intercalate " " (toString bytes.length :: bytes.map toString)

def main : IO Unit := runTuple fun row => do
  let raw :: chunk :: terminal :: size :: bytes := row
    | throw (IO.userError "expected raw flag, chunk, error, destination size and bytes")
  let alphabet := "ABCDEFGHIJKLMNOPQRSTUVWXYZ234567".toList.map Char.toNat
  let enc : Decoding := ⟨fun b => alphabet.idxOf? b, if raw == 0 then some 61 else none⟩
  let bytes := bytes.map Int.toNat
  let budget := bytes.length+2
  let callback := stream chunk.toNat terminal.toNat true budget
  let direct := stream chunk.toNat terminal.toNat false budget
  let (encoded, encodedError, encodedSource) :=
    readEncodedData direct budget 12 (size.toNat % 9) enc.pad.isSome (bytes,0)
  let mut state := newDecoder
  let mut source := (bytes,0)
  let mut rows := [s!"{encodedError} {encodedSource.2} {render encoded}"]
  for capacity in [size.toNat, 0, size.toNat+1, size.toNat] do
    let (next,rest,count,error,destination) :=
      decoderRead enc callback budget state source (List.replicate capacity 165)
    state := next
    source := rest
    rows := rows ++ [s!"{count} {error} {source.2} {state.error} {state.ended} {render state.input} / {render state.output} / {render destination}"]
  return String.intercalate " | " rows
