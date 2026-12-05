import GoDiff.Math.Bits.Tuple
import GoLean.IO.TeeReader

def main : IO Unit := runTuple fun row => do
  let [reader, writer] := row | throw (IO.userError "expected reader and writer tags")
  let tee := GoLean.IO.teeReader reader writer
  return s!"{tee.reader} {tee.writer}"
