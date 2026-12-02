import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Internal.Fips140.Aes.Gcm.Inc32

def main : IO Unit := runTuple fun row => do
  let bytes ← row.mapM (wordInput 8)
  unless bytes.length = 16 do throw (IO.userError "expected 16-byte counter block")
  let render (values : List (BitVec 8)) :=
    String.intercalate "," (values.map (fun b => toString b.toNat))
  return render (GoLean.Crypto.Cipher.gcmInc32 bytes) ++ "|" ++
    render (GoLean.Crypto.Internal.Fips140.Aes.Gcm.gcmInc32 bytes)
