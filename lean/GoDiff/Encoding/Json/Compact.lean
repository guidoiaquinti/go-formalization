import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.Compact

open GoLean.Encoding.Json

def main : IO Unit := runTuple fun row => do
  let flag :: bytes := row | throw (IO.userError "expected formatting result")
  let formatted : Except Unit (List Nat) := if flag == 1 then .ok (bytes.map Int.toNat) else .error ()
  let (out, result) := compact [80, 58] formatted
  let status := match result with
    | .ok () => "ok"
    | .error () => "error"
  return status ++ " " ++ String.intercalate "," (out.map toString)
