import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Ecdsa.PublicKeyECDH

open GoLean.Crypto.Ecdsa

def main : IO Unit := runTuple fun row => do
  let [curveTag, x, y, valid] := row | throw (IO.userError "expected curve, x, y and validity")
  let curve := match curveTag with
    | 224 => ScalarCurve.p224
    | 256 => .p256
    | 384 => .p384
    | 521 => .p521
    | _ => .unsupported
  let hexDigit (n : Nat) := Char.ofNat (if n < 10 then 48 + n else 87 + n)
  let hex (bytes : List Nat) :=
    String.ofList (bytes.flatMap fun b => [hexDigit (b / 16), hexDigit (b % 16)])
  let encoded := match publicKeyBytes curve x y (valid == 1) with
    | .error problem => problem
    | .ok bytes => hex bytes
  let converted := match publicKeyECDH curve x y (valid == 1) with
    | .error problem => problem
    | .ok (selected, bytes) => s!"{selected} {hex bytes}"
  return s!"{encoded} | {converted}"
