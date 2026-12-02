import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.InternalMarshalEncode

open GoLean.Encoding.Json

def main : IO Unit := runTuple fun row => do
  let [shape, mode, initial] := row | throw (IO.userError "expected argument and callback profile")
  let argument := if shape < 2 then MarshalArgument.nilValue
    else if shape == 2 then .value else .pointer
  let callback : Option (Int → MarshalCallbackResult) :=
    if mode == 0 then none
    else some fun value =>
      if mode == 1 then .handled (value + 1) (.ok (toString (value + 1)))
      else if mode == 2 then .handled (value + 1) (.error "callback")
      else .decline
  let (value, called, result) := internalMarshalEncode argument initial
    (fun n => .ok (toString n)) callback
  let output := match result with | .ok s => s | .error e => e
  return s!"{value}|{called}|{output}"
