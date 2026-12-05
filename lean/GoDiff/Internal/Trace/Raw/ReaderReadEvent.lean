import GoDiff.Math.Bits.Tuple
import GoLean.Internal.Trace.Raw.ReaderReadEvent

open GoLean.Internal.Trace.Raw

private def lookup (kind : BitVec 8) : Option BinaryEventSpec :=
  match kind.toNat with
  | 3 => some ⟨2, true, false⟩
  | 5 => some ⟨1, false, true⟩
  | 8 => some ⟨1, false, false⟩
  | _ => none

private def render (bytes : List (BitVec 8)) : String :=
  String.intercalate "," (bytes.map (toString ∘ BitVec.toNat))

def main : IO Unit := runTuple fun row => do
  let width :: bytes := row | throw (IO.userError "expected int width and bytes")
  let (result, rest) := readerReadEvent width.toNat .eof 26 lookup
    (bytes.map (BitVec.ofNat 8 ∘ Int.toNat))
  let outcome := match result with
    | .error (.invalidType _) => "invalid"
    | .error (.stream .eof) => "eof"
    | .error (.stream .unexpectedEOF) => "truncated"
    | .error (.stream .overflow) => "overflow"
    | .error (.stream .other) => "other"
    | .ok event =>
      let args := String.intercalate "," (event.args.map (toString ∘ BitVec.toNat))
      s!"ok:{event.version}:{event.kind.toNat}:{args}:{render event.data}"
  return s!"{outcome}|{render rest}"
