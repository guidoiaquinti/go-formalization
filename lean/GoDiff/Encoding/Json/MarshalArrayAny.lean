import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.MarshalArrayAny

open GoLean.Encoding.Json

def main : IO Unit := runTuple fun row => do
  let [index, nilAsNull, custom] := row | throw (IO.userError "expected array fixture")
  let inputs : Option (List (Except String String)) := match index with
    | 0 => none
    | 1 => some []
    | 2 => some [.ok "true", .ok "null"]
    | _ => some [.ok "true", if custom == 1 then .ok "false" else .error "type", .ok "17"]
  let (bytes, err) := marshalArrayAny inputs (nilAsNull == 1)
  return bytes ++ "|" ++ err.getD "ok"
