import GoDiff.Math.Bits.Tuple
import GoLean.Html.Template.Option

open GoLean.Html.Template

private def options := #["missingkey=default", "missingkey=invalid", "missingkey=zero",
  "missingkey=error", "", "missingkey=unknown", "missingkey=zero=extra"]

def main : IO Unit := runTuple fun row => do
  let initial :: indices := row | throw (IO.userError "missing initial mode")
  let mode : MissingKey := if initial == 0 then .invalid else if initial == 1 then .zero else .error
  let (state, panic) := templateOption mode (indices.map fun i => options[i.toNat]!)
  let code := match state with
    | .invalid => "0"
    | .zero => "1"
    | .error => "2"
  return code ++ "|" ++ panic.getD ""
