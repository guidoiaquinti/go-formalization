import GoDiff.Math.Bits.Tuple
import GoLean.Compress.Gzip.WriterState

open GoLean.Compress.Gzip

private def render (result : Except Int WriterState) : String :=
  match result with
  | .error level => s!"err:{level}"
  | .ok state =>
    let header := state.header
    let clean := header.comment.isEmpty && header.extra.isNone && header.modTime == 0 &&
      header.name.isEmpty && state.buffer.all (· == 0)
    s!"{state.sink} {state.level} {header.os} {state.compressor.isSome} {state.wroteHeader} {state.closed} {state.digest} {state.size} {state.failed} {clean}"

def main : IO Unit := runTuple fun row => do
  let [level, initialized] := row | throw (IO.userError "expected level and initialized flag")
  let state : WriterState := {
    header := {comment := "old", extra := some [1], modTime := 42, name := "old", os := 3}
    sink := 0
    level := 6
    compressor := if initialized == 0 then none else some 0
    wroteHeader := true
    closed := true
    buffer := List.replicate 10 8
    digest := 42
    size := 9
    failed := true
  }
  return s!"{render (newWriter 0)} / {render (newWriterLevel 0 level)} / {render (.ok (writerInit state 1 level))} / {render (.ok (writerReset state 1))}"
