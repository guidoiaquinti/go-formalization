import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Ecdsa.BoringPublicKey

def main : IO Unit := runTuple fun row => do
  let [profile] := row | throw (IO.userError "expected key presence profile")
  let publicResult := GoLean.Crypto.Ecdsa.boringPublicKey (profile != 0)
  let privateResult := GoLean.Crypto.Ecdsa.boringPrivateKey (profile != 0)
  if publicResult != privateResult then
    throw (IO.userError "public and private stub outcomes differ")
  return privateResult
