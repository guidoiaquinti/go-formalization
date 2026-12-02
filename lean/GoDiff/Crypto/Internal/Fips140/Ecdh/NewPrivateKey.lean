import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Internal.Fips140.Ecdh.P256
import GoLean.Crypto.Internal.Fips140.Ecdh.NewPrivateKey

open GoLean.Crypto.Internal.Fips140.Ecdh

def main : IO Unit := runTuple fun row => do
  let curve :: size :: bytes := row | throw (IO.userError "expected curve, key length and bytes")
  let order ← match curve with
    | 224 => pure p224Order
    | 256 => pure p256Order
    | 384 => pure p384Order
    | 521 => pure p521Order
    | _ => throw (IO.userError "unexpected curve")
  let input ← bytes.mapM (wordInput 8)
  let key := input.take size.toNat
  let point := input.drop size.toNat
  let baseMult := fun received =>
    if received == key && !point.isEmpty then .ok point else .error ()
  match newPrivateKey curve.toNat order baseMult key with
  | .invalid => return "invalid"
  | .panic message => return message
  | .key tag scalar encoded =>
    return String.intercalate " " (s!"key {tag} {scalar.length}" ::
      (scalar ++ encoded).map (fun b => toString b.toNat))
