import GoDiff.Math.Bits.Tuple
import GoLean.IO.NopCloser

def main : IO Unit := runTuple fun row => do
  let [reader, writerTo] := row | throw (IO.userError "expected reader and WriterTo tag")
  if writerTo == 2 then
    let (failure, state) := GoLean.IO.nopCloserWriterToClose reader
    return s!"zero writerTo {failure.isNone} {state}"
  return match GoLean.IO.nopCloser reader (writerTo == 1) with
  | .plain endpoint =>
    let (failure, state) := GoLean.IO.nopCloserClose endpoint
    s!"{endpoint} plain {failure.isNone} {state}"
  | .writerTo endpoint =>
    let (failure, state) := GoLean.IO.nopCloserWriterToClose endpoint
    s!"{endpoint} writerTo {failure.isNone} {state}"
