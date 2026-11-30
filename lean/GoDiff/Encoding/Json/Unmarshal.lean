import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.Unmarshal

open GoLean.Encoding.Json

def main : IO Unit := runTuple fun row => do
  let flag :: number :: bytes := row | throw (IO.userError "expected destination and status")
  let input := bytes.map Int.toNat
  let (n, result) := unmarshal (fun source original opts =>
    if source != input || original != (7 : Int) || opts != (label, label) then
      (original, .error "wrong delegation")
    else (number, if flag == 1 then .error "type" else .ok ())) input 7
  let status := match result with
    | .ok () => "ok"
    | .error err => err
  return s!"{status} {n}"
where
  label : Nat := 6596008085030
