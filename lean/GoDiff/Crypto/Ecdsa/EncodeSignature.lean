import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Ecdsa.AddASN1IntBytes

def main : IO Unit := runTuple fun row => do
  let size :: bytes := row | throw (IO.userError "expected length of r and signature components")
  let input ← bytes.mapM (wordInput 8)
  match GoLean.Crypto.Ecdsa.encodeSignature (input.take size.toNat) (input.drop size.toNat) with
  | .error message => return message
  | .ok encoded => return String.intercalate " " (encoded.map (fun b => toString b.toNat))
