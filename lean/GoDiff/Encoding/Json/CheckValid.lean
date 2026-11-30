import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.CheckValid

open GoLean.Encoding.Json

def main : IO Unit := runTuple fun row => do
  let [mode, offset, unread] := row | throw (IO.userError "expected read mode and byte offsets")
  let read : CheckRead String :=
    if mode == 0 then .eof else if mode == 1 then .failure "value" else .value
  let trailing : Except String Unit := if mode == 3 then .error "trailing" else .ok ()
  match checkValid read trailing offset unread (fun n => s!"eof {n}") id with
  | .ok () => return "ok"
  | .error err => return err
