import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Ecdsa.GenerateKey

open GoLean.Crypto.Ecdsa

def main : IO Unit := runTuple fun row => do
  let [tag] := row | throw (IO.userError "expected parameter identity tag")
  let curve := match tag with
    | 224 => ScalarCurve.p224
    | 256 => .p256
    | 384 => .p384
    | 521 => .p521
    | _ => .unsupported
  return match generateKey false true curve (fun bits => .ok bits) (.error "unexpected backend") (.ok 0) with
  | .error problem => problem
  | .ok route => toString route
