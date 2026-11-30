import GoLean.Net.Url.ParseHost
import GoDiff.Math.Bits.Tuple

open GoLean.Net.Url

private def naturals (bytes : List Nat) : String :=
  String.intercalate "," (bytes.map toString)

private def wire (bytes : URLBytes) : String := naturals (bytes.map BitVec.toNat)

def main : IO Unit := runTuple fun row => do
  let strict :: size :: fields := row | throw (IO.userError "expected strict flag and scheme length")
  let data ← fields.mapM (wordInput 8)
  let scheme := data.take size.toNat
  let host := data.drop size.toNat
  return match parseHost (strict == 1) scheme host with
  | .ok output => "ok:" ++ wire output
  | .error .literal => "literal"
  | .error .bracket => "bracket"
  | .error (.port raw) => "port:" ++ wire raw
  | .error (.escaping (.escape raw)) => "escape:" ++ wire raw
  | .error (.escaping (.host byte)) => "host:" ++ toString byte.toNat
  | .error (.address message) => "address:" ++ naturals message
