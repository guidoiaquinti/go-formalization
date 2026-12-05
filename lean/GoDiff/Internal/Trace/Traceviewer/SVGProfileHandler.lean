import GoDiff.Math.Bits.Tuple
import GoLean.Internal.Trace.Traceviewer.SVGProfileHandler

open GoLean.Internal.Trace.Traceviewer

def main : IO Unit := runTuple fun row => do
  let [raw, create, records, write, flush, close, render] := row
    | throw (IO.userError "expected mode and six effect outcomes")
  let result := svgProfileHandler (if raw == 0 then "" else "1")
    ⟨create != 0, records != 0, write != 0, flush != 0, close != 0, render != 0⟩
  return s!"{result.status}|{result.contentType}|{result.pprofError}|{result.outcome}"
