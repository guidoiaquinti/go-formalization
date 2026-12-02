import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Internal.Fips140.Ecdh.NewPublicKey

open GoLean.Crypto.Internal.Fips140.Ecdh

def main : IO Unit := runTuple fun row => do
  let curve :: status :: bytes := row | throw (IO.userError "expected curve, parser status and bytes")
  let key ← bytes.mapM (wordInput 8)
  let parse := fun input =>
    if input != key then .error "wrong parser input"
    else if status == 0 then .ok ()
    else .error s!"parser {status}"
  match newPublicKey curve.toNat parse key with
  | .error message => return message
  | .ok (name, encoding) =>
    return String.intercalate " " (s!"key {name}" :: encoding.map (fun b => toString b.toNat))
