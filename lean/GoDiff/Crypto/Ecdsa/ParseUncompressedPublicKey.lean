import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Ecdsa.ParseUncompressedPublicKey

open GoLean.Crypto.Ecdsa

def main : IO Unit := runTuple fun row => do
  let helper :: tag :: valid :: raw := row | throw (IO.userError "expected curve and point encoding")
  let curve := match tag with
    | 224 => ScalarCurve.p224
    | 256 => .p256
    | 384 => .p384
    | 521 => .p521
    | _ => .unsupported
  let parse := if helper == 1 then parseUncompressedPublicKeyHelper else parseUncompressedPublicKey
  return match parse curve (raw.map Int.toNat) (valid == 1) with
  | .error problem => problem
  | .ok (x, y) => s!"{x} {y}"
