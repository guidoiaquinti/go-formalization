import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.MakeTimeArshaler

open GoLean.Encoding.Json

def main : IO Unit := runTuple fun row => do
  let [kind, mode, input, merge] := row | throw (IO.userError "expected time arshaler fixture")
  let typ : TimeArshalerType := if kind == 0 then .duration else if kind == 1 then .time else .other
  let selection : TimeArshalerSelection :=
    if mode == 4 then .invalid else if mode ≥ 2 then .explicit true else .default
  let (nonDefault, route) := makeTimeArshaler typ selection (mode == 1 || mode == 3) false
  let initial := if kind == 0 then "1000000000" else "1"
  let (encoded, value, status) := match route with
    | .original => ("\"fallback\"", "77", "ok")
    | .reject err => (err, initial, err)
    | .formatted quoted =>
      let output := if quoted then "\"1970-01-01T00:00:01Z\"" else "1"
      let parsed := if kind == 0 then "2000000000" else "2"
      match input with
      | 0 => (output, parsed, "ok")
      | 1 => (output, if merge == 1 then initial else if kind == 1 then "zero" else "0", "ok")
      | _ => (output, initial, "type")
  return s!"{nonDefault}|{encoded}|{value}|{status}"
