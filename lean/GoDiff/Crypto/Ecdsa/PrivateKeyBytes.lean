import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Ecdsa.PrivateKeyECDH

open GoLean.Crypto.Ecdsa

def main : IO Unit := runTuple fun row => do
  let [curveTag, pointTag, d] := row | throw (IO.userError "expected curve, point and scalar")
  let curve := match curveTag with
    | 224 => ScalarCurve.p224
    | 256 => .p256
    | 384 => .p384
    | 521 => .p521
    | _ => .unsupported
  let coordinateError := match pointTag with
    | 1 => some "negative coordinate"
    | 2 => some "overflowing coordinate"
    | _ => none
  let hexDigit (n : Nat) := Char.ofNat (if n < 10 then 48 + n else 87 + n)
  let hex (bytes : List Nat) :=
    String.ofList (bytes.flatMap fun b => [hexDigit (b / 16), hexDigit (b % 16)])
  let encoded := match privateKeyBytes curve d coordinateError (pointTag == 0) with
    | .error problem => problem
    | .ok bytes => hex bytes
  let converted := match privateKeyECDH curve d coordinateError (pointTag == 0) with
    | .error problem => problem
    | .ok (selected, bytes) => s!"{selected} {hex bytes}"
  return s!"{encoded} | {converted}"
