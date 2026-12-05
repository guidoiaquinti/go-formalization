import GoDiff.Math.Bits.Tuple
import GoLean.Compress.Zlib.WriterFlow

open GoLean.Compress.Zlib

private def render (state : Flow) (count : Nat) : String :=
  let scratch := String.intercalate "," (state.scratch.map toString)
  s!"{count} {state.header} {state.failed} {state.digest.toNat} {scratch}"

def main : IO Unit := runTuple fun row => do
  let header :: sticky :: headerError :: writeCount :: writeError :: flushError ::
    closeError :: trailerError :: bytes := row
    | throw (IO.userError "expected writer state, scripted results and input")
  let state : Flow := ⟨header != 0,sticky != 0,1,[1,2,3,4]⟩
  let (written,count) := writerWrite state (headerError != 0) (bytes.map (fun b => UInt8.ofNat b.toNat))
    (fun _ => (writeCount.toNat,writeError != 0))
  let flushed := writerFlush state (headerError != 0) (fun _ => flushError != 0)
  let closed := writerClose state (headerError != 0) (fun _ => closeError != 0) (fun _ => trailerError != 0)
  return s!"{render written count} / {render flushed 0} / {render closed 0}"
