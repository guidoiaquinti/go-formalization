import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Ecdsa.ParseRawPrivateKey

open GoLean.Crypto.Ecdsa

def main : IO Unit := runTuple fun row => do
  let tag :: x :: y :: raw := row | throw (IO.userError "expected curve, public point and raw scalar")
  let curve := match tag with
    | 224 => ScalarCurve.p224
    | 256 => .p256
    | 384 => .p384
    | 521 => .p521
    | _ => .unsupported
  return match parseRawPrivateKey curve (raw.map Int.toNat) (x.toNat, y.toNat) with
  | none => "rejected"
  | some (d, a, b) => s!"{d} {a} {b}"
