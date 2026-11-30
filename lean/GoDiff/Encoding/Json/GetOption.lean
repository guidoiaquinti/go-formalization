import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.GetOption

open GoLean.Encoding.Json

def main : IO Unit := runTuple fun row => do
  let [fixture, mode] := row | throw (IO.userError "expected option fixture and query")
  let opts : ComposeOptions.Source :=
    match fixture with
    | 1 => .bools 524288
    | 2 => .bools 524289
    | 3 => .indent [9]
    | 4 => .indent []
    | 5 => .structure (ComposeOptions.join (some {}) [.indent [32], .bools 524289]).state
    | _ => .missing
  let result := getPublicOption opts (0 : Nat) fun argument =>
    if argument != 0 then .error "wrong zero"
    else if mode == 0 then .ok (.bools 524288)
    else if mode == 1 then .ok .indent else .error "setter panic"
  match result.outcome with
  | .ok (.boolean value, present) => return s!"{result.called} {value} {present}"
  | .ok (.bytes value, present) =>
    return s!"{result.called} {value.head?.getD 0} {present}"
  | .ok (.number value, present) => return s!"{result.called} {value} {present}"
  | .error message => return s!"{result.called} {message}"
