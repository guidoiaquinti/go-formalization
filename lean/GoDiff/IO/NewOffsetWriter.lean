import GoDiff.Math.Bits.Tuple
import GoLean.IO.NewOffsetWriter

def main : IO Unit := runTuple fun row => do
  let [writer, offset] := row | throw (IO.userError "expected writer and offset")
  let state := GoLean.IO.newOffsetWriter writer offset
  return s!"{state.writer} {state.base} {state.offset}"
