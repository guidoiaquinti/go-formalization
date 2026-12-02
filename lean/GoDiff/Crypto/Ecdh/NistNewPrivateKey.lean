import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Ecdh.NistNewPrivateKey

def main : IO Unit := runTuple fun row => do
  let mode :: bytes := row | throw (IO.userError "expected callback mode and encoding")
  let key ← bytes.mapM (wordInput 8)
  let parse := fun input =>
    if input != key then .error "wrong backend input"
    else if mode == 1 then .error "callback rejected key"
    else
      let after := if mode == 2 then input.modify 0 (· ^^^ 255) else input
      .ok (after, (7 : Nat))
  let publicKey := fun token : Nat => if token == 7 then .ok 11 else .error "wrong backend key"
  match GoLean.Crypto.Ecdh.nistNewPrivateKey false parse publicKey key with
  | .error message => return message
  | .ok (encoding, backend, pub) =>
    return String.intercalate " " (s!"key {backend} {pub}" :: encoding.map (fun b => toString b.toNat))
