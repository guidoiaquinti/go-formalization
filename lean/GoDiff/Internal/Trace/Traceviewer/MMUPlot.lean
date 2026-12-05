import GoDiff.Math.Bits.Tuple
import GoLean.Internal.Trace.Traceviewer.MMUPlot

open GoLean.Internal.Trace.Traceviewer

def main : IO Unit := runTuple fun row => do
  let [fail, distribution, zero, span, full] := row | throw (IO.userError "expected plot case")
  let util : Float := if zero == 1 then 0 else 0.5
  let inputs := if fail == 1 then none else
    some (⟨[(0, span)], fun _ => util, fun _ q => q.map fun _ => util⟩ : MMUPlotInputs)
  match mmuHandlePlot inputs (if distribution == 1 then "stw|mut|assist" else "mutator") with
  | none => return "500"
  | some plot =>
    let summary := [toString plot.xMin, toString plot.xMax, toString plot.curve.length,
      toString (plot.quantiles.map List.length |>.getD 0)]
    let windows := if full == 1 then plot.curve.map (fun row => toString row.1) else []
    return String.intercalate " " (summary ++ windows)
