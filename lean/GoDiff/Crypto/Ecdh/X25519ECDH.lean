import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Ecdh.X25519ECDH

open GoLean.Crypto.Ecdh

def main : IO Unit := runTuple fun row => do
  let outcome ← match row with
    | [0] => pure (x25519ECDH (fun _ _ => []) none (some []))
    | [1] => pure (x25519ECDH (fun _ _ => []) (some []) none)
    | 2 :: bytes =>
      if bytes.length != 96 then throw (IO.userError "expected scalar, point and multiplication output")
      let data ← bytes.mapM (wordInput 8)
      let scalar := data.take 32
      let point := (data.drop 32).take 32
      let multiply := fun a b => if a == scalar && b == point then data.drop 64 else []
      pure (x25519ECDH multiply (some scalar) (some point))
    | _ => throw (IO.userError "unexpected exchange fixture")
  match outcome with
  | .nilKey => return "panic"
  | .lowOrder => return "low order"
  | .shared secret =>
    return String.intercalate " " ("shared" :: secret.map (fun b => toString b.toNat))
