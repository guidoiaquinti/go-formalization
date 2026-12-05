import GoDiff.Math.Bits.Tuple
import GoLean.IO.Copy

open GoLean.IO

def main : IO Unit := runTuple fun row => do
  let [writerTo, readerFrom, scratch] := row | throw (IO.userError "expected copy profile")
  let buffer := if scratch < 0 then none else some scratch.toNat
  let render : CopyRoute → String
    | .writerTo => "WriterTo"
    | .readerFrom => "ReaderFrom"
    | .buffered size => s!"buffer {size}"
  let simple := render (copy (writerTo == 1) (readerFrom == 1))
  let buffered := match copyBuffer (writerTo == 1) (readerFrom == 1) buffer with
    | .ok route => render route
    | .error _ => "panic"
  return s!"{simple} | {buffered}"
