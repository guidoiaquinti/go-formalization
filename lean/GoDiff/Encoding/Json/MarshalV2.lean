import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.MarshalV2

open GoLean.Encoding.Json

def main : IO Unit := runTuple fun row => do
  let legacy :: failed :: bytes := row | throw (IO.userError "expected Marshal outcome")
  let (buffer, err) := marshalV2 (fun suppress =>
    (bytes.map Int.toNat, if !suppress then some "newline" else if failed == 1 then some "error" else none))
    (legacy == 1) (fun _ => "legacy")
  let out := (buffer.map fun bs => String.intercalate "," (bs.map toString)).getD "-"
  return (err.getD "ok") ++ "|" ++ out
