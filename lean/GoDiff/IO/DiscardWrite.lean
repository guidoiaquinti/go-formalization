import GoDiff.Math.Bits.Tuple
import GoLean.IO.Discard

def main : IO Unit := runTuple fun row => do
  let _ :: bytes := row | throw (IO.userError "expected byte list marker")
  let (count, failure) := GoLean.IO.discardWrite bytes
  return s!"{count} {failure.isNone}"
