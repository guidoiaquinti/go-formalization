import GoDiff.Math.Bits.Tuple
import GoLean.Bufio.ScanLines

open GoLean.Bufio

private def renderSlice (s : ScanSlice) : String :=
  match s.storage with
  | none => "nil"
  | some storage => s!"{storage.length} [{String.intercalate "," (s.bytes.map toString)}]"

private def render (result : ScanResult) : String :=
  match result with
  | .error _ => "panic"
  | .ok (advance, token) => s!"{advance} {renderSlice token}"

def main : IO Unit := runTuple fun row => do
  let eof :: length :: nonNil :: storage := row
    | throw (IO.userError "expected EOF, length, nil flag and backing bytes")
  let s : ScanSlice := ⟨if nonNil = 1 then some (storage.map Int.toNat) else none, length.toNat⟩
  return String.intercalate " | " [render (scanBytes s (eof == 1)), render (scanLines s (eof == 1)), renderSlice (dropCR s)]
