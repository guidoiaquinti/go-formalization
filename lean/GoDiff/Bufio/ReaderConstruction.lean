import GoDiff.Math.Bits.Tuple
import GoLean.Bufio.ReaderConstruction

open GoLean.Bufio

private def render (result : ReaderOutcome) : String :=
  match result with
  | .nilReceiver => "panic"
  | .reader reused state => s!"{if reused then 1 else 0} {state.size} {state.buffered}"

def main : IO Unit := runTuple fun row => do
  let [kind, size, buffered, request] := row
    | throw (IO.userError "expected input kind, size, buffered count and request")
  let state : ReaderState := ⟨size.toNat, buffered.toNat⟩
  let input ← match kind with
    | 0 => pure ReaderInput.ordinary
    | 1 => pure (.buffered state)
    | 2 => pure .nilBuffered
    | _ => throw (IO.userError "invalid reader input kind")
  let size := (readerSize (if kind = 2 then none else some state)).map toString
  return s!"{render (newReaderSize input request)} | {render (newReader input)} | {size.getD "panic"}"
