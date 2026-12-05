import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Internal.Fips140.Ecdh.GenerateKey
import GoLean.Crypto.Internal.Fips140.Ecdh.P256

open GoLean.Crypto.Internal.Fips140.Ecdh

def main : IO Unit := runTuple fun row => do
  let [curve, profile] := row | throw (IO.userError "expected curve and reader profile")
  let order := if curve == 521 then p521Order else p256Order
  let tail : List (BitVec 8) := List.replicate (order.length - 2) 0
  let good := (if curve == 521 then 0xfe else 0) :: 0 :: tail
  let zero := 0 :: 0x42 :: tail
  let tooHigh := order.set 1 ((order[1]?.getD 0) ^^^ 0x42)
  let reads := match profile with
    | 0 => [.error "reader error"]
    | 1 => [.ok good]
    | 2 => [.ok zero, .ok good]
    | _ => [.ok tooHigh, .error "reader error"]
  match generateKey curve.toNat order (fun _ => .ok [4, 1]) (fun _ _ => .ok ()) reads with
  | .readError message => return message
  | .key key _ =>
    return String.intercalate " " ("key" :: key.map (fun b => toString b.toNat))
  | _ => throw (IO.userError "unexpected generation outcome")
