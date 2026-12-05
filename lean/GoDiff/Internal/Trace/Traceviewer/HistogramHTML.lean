import GoDiff.Math.Bits.Tuple
import GoLean.Internal.Trace.Traceviewer.HistogramHTML

open GoLean.Internal.Trace.Traceviewer

def main : IO Unit := runTuple fun row => do
  let present :: count :: minimum :: maximum :: length :: series := row
    | throw (IO.userError "expected histogram and bucket boundaries")
  let buckets := (series.take length.toNat).map Int.toNat
  let boundaries := series.drop length.toNat
  let state := if present = 0 then none else
    some (HistogramDisplay.mk count.toNat buckets minimum.toNat maximum.toNat)
  let result := histogramToHTML state (fun i => boundaries[i]?.getD 0)
    (fun lo hi => s!"\"/window?low={lo}&high={hi}\"")
  return "html|" ++ result.replace "\n" "\\n"
