import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.MarshalFunc

open GoLean.Encoding.Json

def main : IO Unit := runTuple fun row => do
  let [legacy, fixture] := row | throw (IO.userError "expected semantic profile and callback result")
  let callback : Except MarshalFuncError (List Nat) :=
    if fixture == 1 then .error (.callback false)
    else if fixture == 2 then .error (.callback true)
    else .ok (if fixture == 3 then [33] else [52, 50])
  match marshalFunc (legacy == 1) callback
      (fun bytes => if bytes == [52, 50] then .ok () else .error .syntax) with
  | .ok () => return "ok"
  | .error err => return err
