import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.Marshal

open GoLean.Encoding.Json

def main : IO Unit := runTuple fun row => do
  let status :: bytes := row | throw (IO.userError "expected marshaling outcome")
  let encoded : Except String (List Nat) :=
    if status == 1 then .ok (bytes.map Int.toNat) else .error "error"
  match marshal (fun result options =>
    if options == (6596008085030, 6596008085030) then result else .error "options") encoded with
  | .error err => return err
  | .ok result => return "ok " ++ String.intercalate "," (result.map toString)
