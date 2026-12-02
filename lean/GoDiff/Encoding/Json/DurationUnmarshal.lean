import GoDiff.Math.Bits.Tuple
import GoLean.Time.DurationParse
import GoLean.Encoding.Json.ParseDurationBase10
import GoLean.Encoding.Json.DurationUnmarshal

open GoLean.Encoding.Json

def main : IO Unit := runTuple fun row => do
  let mode :: sourceMode :: duration :: raw := row
    | throw (IO.userError "expected duration dispatch fixture")
  let format : DurationFormat :=
    if mode == 0 then .units else if mode == 1 then .iso8601 else .decimal ((mode - 2).toNat * 3)
  let parse (expected : Int) (_ : List Nat) : Int × Bool :=
    if sourceMode == expected then (duration, false) else (0, true)
  let parseUnits (input : List Nat) : Int × Bool :=
    match GoLean.Time.parseDuration input with
    | .ok value => (value, false)
    | .error _ => (0, true)
  let (value, failed) := unmarshalDuration format (raw.map Int.toNat)
    parseUnits (parse 1) (fun width input =>
      let (value, status) := parseDurationBase10 input width
      (value, status != "ok"))
  return s!"{value} {failed}"
