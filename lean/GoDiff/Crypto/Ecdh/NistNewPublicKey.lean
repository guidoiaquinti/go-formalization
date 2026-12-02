import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Ecdh.NistNewPublicKey

def main : IO Unit := runTuple fun row => do
  let mode :: bytes := row | throw (IO.userError "expected callback mode and encoding")
  let key ← bytes.mapM (wordInput 8)
  let backend := fun input =>
    if input != key then .error "wrong backend input"
    else if mode == 1 then .error "callback rejected key"
    else .ok ()
  match GoLean.Crypto.Ecdh.nistNewPublicKey false backend key with
  | .error message => return message
  | .ok (encoding, _) =>
    return String.intercalate " " ("key" :: encoding.map (fun b => toString b.toNat))
