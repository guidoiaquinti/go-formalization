import GoDiff.Math.Bits.Tuple
import GoLean.Compress.Flate.DeflateLazy

open GoLean.Compress.Flate

def main : IO Unit := runTuple fun row => do
  let [index, windowEnd, maxInsertIndex, sync] := row
    | throw (IO.userError "expected lazy deflate state")
  let (nextIndex, nextMaxInsertIndex) := deflateLazy index windowEnd maxInsertIndex (sync != 0)
  return s!"{nextIndex} {nextMaxInsertIndex}"
