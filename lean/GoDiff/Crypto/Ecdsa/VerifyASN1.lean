import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Ecdsa.VerifyASN1

open GoLean.Crypto.Ecdsa

def main : IO Unit := runTuple fun row => do
  let [hashLength, tag, accepts] := row | throw (IO.userError "expected hash size and verifier profile")
  let parameters := match tag with
    | 224 => VerifyASN1Parameters.p224
    | 256 => .p256
    | 384 => .p384
    | 521 => .p521
    | _ => .legacy
  return toString (verifyASN1 hashLength.toNat false parameters
    (fun selected => if selected == tag.toNat then accepts == 1 else accepts != 1)
    (accepts != 1) (if tag == 0 then accepts == 1 else accepts != 1))
