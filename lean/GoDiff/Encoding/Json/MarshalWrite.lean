import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.MarshalWrite

open GoLean.Encoding.Json

def main : IO Unit := runTuple fun row => do
  let [legacy, fixture] := row | throw (IO.userError "expected streaming fixture")
  let encode (suppress : Bool) (existing : String) :=
    if !suppress then (existing, some "newline")
    else if fixture == 0 then (existing ++ "[7,8]", none)
    else if fixture == 1 then (existing ++ "[7", some "write")
    else if fixture == 2 then (existing, some "type")
    else (existing, some "write")
  let (out, err) := marshalWrite encode (legacy == 1)
    (fun e => if e == "type" then "legacy type" else e) "P:"
  return (err.getD "ok") ++ "|" ++ out
