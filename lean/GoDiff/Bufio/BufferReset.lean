import GoDiff.Math.Bits.Tuple
import GoLean.Bufio.BufferReset

open GoLean.Bufio

private def fields (xs : List Int) : String := String.intercalate " " (xs.map toString)

private def renderReader (result : Except Unit (Option ReaderBufferState)) : String :=
  match result with
  | .error _ => "panic"
  | .ok none => "nil"
  | .ok (some s) =>
    fields [s.buffer.getD (-1), s.readIndex, s.writeIndex, s.source,
      if s.hasError then 1 else 0, s.lastByte, s.lastRuneSize]

private def renderWriter (result : Except Unit (Option WriterBufferState)) : String :=
  match result with
  | .error _ => "panic"
  | .ok none => "nil"
  | .ok (some s) =>
    fields [s.buffer.getD (-1), s.count, s.destination, if s.hasError then 1 else 0]

private def length (n : Int) : Option Int := if n < 0 then none else some n
private def count (value : Option Int) : String := (value.map toString).getD "panic"

def main : IO Unit := runTuple fun row => do
  let [nilRecv, size, r, w, n, hasErr, lastByte, lastRune, target, privateSize] := row
    | throw (IO.userError "expected reset and buffer fields")
  let reader := if nilRecv = 1 then none
    else some (⟨length size, r, w, 2, hasErr = 1, lastByte, lastRune⟩ : ReaderBufferState)
  let writer := if nilRecv = 1 then none
    else some (⟨length size, n, 2, hasErr = 1⟩ : WriterBufferState)
  let direct := if nilRecv = 1 then .error ()
    else .ok (some (readerResetFields (length privateSize) target))
  return String.intercalate " | " [
    renderReader (readerReset reader (target == 3) target), renderReader direct,
    renderWriter (writerReset writer (target == 3) target),
    count (readerBuffered reader), count (writerBuffered writer), count (writerAvailable writer)]
