import GoDiff.Math.Bits.Tuple
import GoLean.IO.LimitReader

def main : IO Unit := runTuple fun row => do
  let [reader, remaining] := row | throw (IO.userError "expected reader tag and remaining count")
  let limited := GoLean.IO.limitReader reader remaining
  return s!"{limited.reader} {limited.remaining}"
