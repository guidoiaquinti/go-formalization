import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.UnmarshalFunc

open GoLean.Encoding.Json

def main : IO Unit := runTuple fun row => do
  let [legacy, fixture] := row | throw (IO.userError "expected unmarshal fixture")
  let read : Except String (List Nat) := if fixture == 3 then .error "syntax" else .ok [52, 50]
  let (value, result) := unmarshalFunc (legacy == 1) read
    (fun bytes _ =>
      if bytes != [52, 50] then (99, some .callback)
      else (42, if fixture == 1 then some .callback
        else if fixture == 2 then some .unsupported else none)) (7 : Nat)
  let status := match result with
    | .ok () => "ok"
    | .error err => err
  return s!"{status} {value}"
