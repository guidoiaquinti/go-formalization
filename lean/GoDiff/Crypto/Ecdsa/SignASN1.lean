import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Ecdsa.SignASN1

open GoLean.Crypto.Ecdsa

def main : IO Unit := runTuple fun row => do
  let [hashLength, tag, status] := row | throw (IO.userError "expected hash size and signing profile")
  let curve := match tag with
    | 224 => ScalarCurve.p224
    | 256 => .p256
    | 384 => .p384
    | 521 => .p521
    | _ => .unsupported
  let outcome : Except String Unit := match status with
    | 1 => .error "negative coordinate"
    | 2 => .error "overflowing coordinate"
    | 3 => .error "ecdsa: private key scalar is zero or negative"
    | 4 => .error "ecdsa: private key scalar too large"
    | 5 => .error "input overflows the modulus"
    | _ => .ok ()
  let wrong : Except String Unit := .error "unexpected backend"
  let result := signASN1 hashLength.toNat false true curve
    (fun bits => if bits == tag.toNat then outcome else wrong) wrong
    (if tag == 0 then outcome else wrong)
  return match result with
  | .ok () => "signed"
  | .error problem => problem
