import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Ecdsa.AddASN1IntBytes

def main : IO Unit := runTuple fun row => do
  let 0 :: bytes := row | throw (IO.userError "expected integer encoding")
  match GoLean.Crypto.Ecdsa.addASN1IntBytes (← bytes.mapM (wordInput 8)) with
  | .error message => return message
  | .ok encoded => return String.intercalate " " (encoded.map (fun b => toString b.toNat))
