import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.UnmarshalRead

open GoLean.Encoding.Json

def main : IO Unit := runTuple fun row => do
  let [legacy, token, trailing, initial] := row
    | throw (IO.userError "expected four Unmarshal fields")
  let tail := if trailing == 1 then some "syntax" else none
  let lookahead := if token == 3 then some "syntax" else tail
  let decode (old : Int) :=
    if token == 3 then (old, some "syntax")
    else if token == 2 then (old, some "type")
    else (token, none)
  let transform (err : String) := if err == "type" then "legacy-type" else err
  let (value, err) := unmarshalRead (legacy == 1) initial none lookahead decode tail transform
  return s!"{value} {err.getD "ok"}"
