import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Ecdsa.CurveToECDH

open GoLean.Crypto.Ecdsa

def main : IO Unit := runTuple fun row => do
  let [profile] := row | throw (IO.userError "expected curve profile")
  let curve := match profile with
    | 0 => CurveIdentity.p256
    | 1 => .p384
    | 2 => .p521
    | _ => .other
  return ((curveToECDH curve).map toString).getD "nil"
