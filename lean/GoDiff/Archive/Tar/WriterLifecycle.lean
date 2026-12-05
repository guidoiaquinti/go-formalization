import GoDiff.Math.Bits.Tuple
import GoLean.Archive.Tar.WriterLifecycle

open GoLean.Archive.Tar

private def renderState (w : RegularWriter) : String :=
  s!"{w.remaining}:{w.padding}:{w.sticky}:{w.calls}"

private def renderStep (out : WriterOutcome) : String :=
  let sink := out.events.map fun e => s!"{e.requested}:{e.accepted}:{e.byte}"
  s!"{out.count}:{out.status}:{renderState out.state}[{String.intercalate "," sink}]"

private def steps (script : SinkScript) (state : RegularWriter) : List Int → IO (List String)
  | [] => pure []
  | opcode :: size :: tail => do
    let out := if opcode == 0 then writerWrite script state size.toNat (size.toNat % 251 + 1)
      else if opcode == 1 then writerFlush script state else writerClose script state
    return renderStep out :: (← steps script out.state tail)
  | _ => throw (IO.userError "incomplete tar writer step")

def main : IO Unit := runTuple fun row => do
  let fileSize :: hasHeader :: failCall :: acceptedOnError :: ops := row
    | throw (IO.userError "expected tar writer lifecycle")
  let start := if hasHeader == 0 then newWriter else
    {newWriter with remaining := fileSize.toNat, padding := (blockPadding fileSize).toNat}
  let trace ← steps ⟨failCall.toNat, acceptedOnError.toNat⟩ start ops
  return String.intercalate " | " (renderState newWriter :: trace)
