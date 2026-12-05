import GoDiff.Math.Bits.Tuple
import GoLean.Bufio.WriterConstruction

open GoLean.Bufio

private def render (result : WriterOutcome) : String :=
  match result with
  | .nilReceiver => "panic"
  | .writer reused state => s!"{if reused then 1 else 0} {state.size} {state.buffered}"

def main : IO Unit := runTuple fun row => do
  let [kind, size, buffered, request, readerRef, writerRef] := row
    | throw (IO.userError "expected input kind, size, buffered count, request and two reference tokens")
  let state : WriterState := ⟨size.toNat, buffered.toNat⟩
  let input ← match kind with
    | 0 => pure WriterInput.ordinary
    | 1 => pure (.buffered state)
    | 2 => pure .nilBuffered
    | _ => throw (IO.userError "invalid writer input kind")
  let size := (writerSize (if kind = 2 then none else some state)).map toString
  let ref (token : Int) := if token = 0 then none else some token.toNat
  let pair := newReadWriter (ref readerRef) (ref writerRef)
  return s!"{render (newWriterSize input request)} | {render (newWriter input)} | {size.getD "panic"} | {pair.readerRef.getD 0} {pair.writerRef.getD 0}"
