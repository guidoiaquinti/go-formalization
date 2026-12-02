import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.MakeBoolArshaler

open GoLean.Encoding.Json

def main : IO Unit := runTuple fun row => do
  let [tag, stringify, legacy, format, merge, initial, code] := row
    | throw (IO.userError "expected Boolean options and fixture")
  let token : BoolInput := match code with
    | 0 => .null
    | 1 => .boolean true
    | 2 => .boolean false
    | 3 => .string "true"
    | 4 => .string "false"
    | 5 => .string "null"
    | 6 => .string "bad"
    | _ => .other
  let (encoded, result, status) := makeBoolArshaler
    ⟨tag == 1, stringify == 1, legacy == 1, format == 1, merge == 1⟩ (initial == 1) token
  let output := match encoded with | .ok text => text | .error err => err
  return s!"{output}|{result}|{status}"
