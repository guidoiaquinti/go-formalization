import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.MarshalValueAny

open GoLean.Encoding.Json

def main : IO Unit := runTuple fun row => do
  let [kind, overridden, nilAsNull] := row | throw (IO.userError "expected any fixture")
  let input : AnyMarshalInput := match kind with
    | 0 => .null
    | 1 => .boolean false
    | 2 => .boolean true
    | 3 => .string "\"a\\\"b\""
    | 4 => .float (some "1.5")
    | 5 | 6 => .float none
    | 7 | 8 => .object
    | 9 | 10 => .array
    | _ => .other
  let fallback := if overridden == 1 then (true, .ok "\"custom\"")
    else (false, if kind == 11 then .ok "17" else .error "type")
  let (called, result) := marshalValueAny input
    (.ok (if kind == 8 && nilAsNull == 1 then "null" else "{}"))
    (.ok (if kind == 10 && nilAsNull == 1 then "null" else "[]")) fallback
  let output := match result with | .ok s => s | .error e => e
  return s!"{called}|{output}"
