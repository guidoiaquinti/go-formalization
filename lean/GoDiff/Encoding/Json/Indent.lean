import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.Indent

open GoLean.Encoding.Json

def main : IO Unit := runTuple fun row => do
  let flag :: size :: bytes := row | throw (IO.userError "expected status and source size")
  let source := (bytes.take size.toNat).map Int.toNat
  let formatted : Except Unit (List Nat) :=
    if flag == 1 then .ok ((bytes.drop size.toNat).map Int.toNat) else .error ()
  let (out, result) := indent [80, 58] source formatted
  let status := match result with
    | .ok () => "ok"
    | .error () => "error"
  return status ++ " " ++ String.intercalate "," (out.map toString)
