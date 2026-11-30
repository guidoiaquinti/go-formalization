import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.UnmarshalRead

open GoLean.Encoding.Json

def main : IO Unit := runTuple fun row => do
  let [legacy, valid, token, suffix, initial] := row
    | throw (IO.userError "expected five UnmarshalRead fields")
  let referenceError := if valid == 0 then some "reference" else none
  let tail := if suffix == 2 then some "syntax" else none
  let decode (old : Int) :=
    if token == 2 then (old, some "type")
    else (token, none)
  let transform (err : String) := if err == "type" then "legacy-type" else err
  let (value, err) := unmarshalRead (legacy == 1) initial referenceError tail decode tail transform
  return s!"{value} {err.getD "ok"}"
