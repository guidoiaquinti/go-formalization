import GoLean.Net.Url.ParseAuthority
import GoDiff.Math.Bits.Tuple

open GoLean.Net.Url

private def naturals (bytes : List Nat) : String := String.intercalate "," (bytes.map toString)
private def wire (bytes : URLBytes) : String := naturals (bytes.map BitVec.toNat)

private def escapeWire : UnescapeError → String
  | .escape raw => "escape:" ++ wire raw
  | .host byte => "host:" ++ toString byte.toNat

private def hostError : ParseHostError → String
  | .literal => "literal"
  | .bracket => "bracket"
  | .port raw => "port:" ++ wire raw
  | .escaping fault => escapeWire fault
  | .address message => "address:" ++ naturals message

def main : IO Unit := runTuple fun row => do
  let strict :: size :: fields := row | throw (IO.userError "expected strict flag and scheme length")
  let data ← fields.mapM (wordInput 8)
  let scheme := data.take size.toNat
  let authority := data.drop size.toNat
  return match parseAuthority (strict == 1) scheme authority with
  | .ok (none, host) => "ok:" ++ wire host ++ "|none"
  | .ok (some info, host) =>
    String.intercalate "|" ["ok:" ++ wire host, wire info.username, wire info.password,
      toString info.passwordSet]
  | .error (.host fault) => hostError fault
  | .error .userinfo => "userinfo"
  | .error (.escape fault) => escapeWire fault
