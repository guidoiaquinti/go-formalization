import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Internal.Fips140.Ecdh.P256

open GoLean.Crypto.Internal.Fips140.Ecdh

def main : IO Unit := runTuple fun row => do
  let [curve, profile] := row | throw (IO.userError "expected order profile")
  let (build, initial) ← match curve with
    | 224 => pure (p224, p224Order)
    | 256 => pure (p256, p256Order)
    | 384 => pure (p384, p384Order)
    | 521 => pure (p521, p521Order)
    | _ => throw (IO.userError "unexpected curve")
  let (first, next) := build 0 0 initial
  let order := if profile == 0 then initial else initial.set 0 0x5a
  let (second, _) := build next 0 order
  let fresh := first.allocation != second.allocation
  let shared := first.orderStorage == second.orderStorage
  let constructor := match second.constructor with
    | .p224 => "NewP224Point"
    | .p256 => "NewP256Point"
    | .p384 => "NewP384Point"
    | .p521 => "NewP521Point"
  return String.intercalate " " (s!"{second.name} {constructor} {fresh} {shared}" ::
    second.order.map (fun b => toString b.toNat))
