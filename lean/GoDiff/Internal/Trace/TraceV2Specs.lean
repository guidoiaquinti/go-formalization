import GoDiff.Math.Bits.Tuple
import GoLean.Internal.Trace.TraceV2Specs

open GoLean.Internal.Trace.TraceV2

private def renderList (render : α → String) : Option (List α) → String
  | none => "-"
  | some values => "+" ++ String.intercalate "," (values.map render)

def main : IO Unit := runTuple fun row => do
  let [index] := row | throw (IO.userError "expected spec index")
  let some entry := traceV2Specs[index.toNat]?
    | throw (IO.userError "spec index out of bounds")
  return String.intercalate " " [toString traceV2Specs.length, "n:" ++ entry.name,
    renderList id entry.args, renderList toString entry.stringIDs, renderList toString entry.stackIDs,
    toString entry.startEvent, toString entry.isTimedEvent, toString entry.hasData,
    toString entry.isStack, toString entry.experiment]
