import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Internal.Fips140.Aes.NewOutlined

open GoLean.Crypto.Aes

private def render (width : Nat) (result : CipherResult) : String :=
  match result with
  | .invalidSize n => keySizeError width n
  | .initialized bytes blockSize =>
    s!"{blockSize}:" ++ String.intercalate "," (bytes.map (fun b => toString b.toNat))

def main : IO Unit := runTuple fun row => do
  let width :: count :: raw := row | throw (IO.userError "expected width, length and key")
  let key ← raw.mapM (wordInput 8)
  unless key.length = count.toNat do throw (IO.userError "wrong key length")
  let outlined := match GoLean.Crypto.Internal.Fips140.Aes.newOutlined 7 key with
    | .error size => keySizeError width.toNat size
    | .ok (identity, bytes, size) =>
      s!"{identity}:" ++ render width.toNat (.initialized bytes size)
  return render width.toNat (newCipher key) ++ "|" ++
    render width.toNat (GoLean.Crypto.Internal.Fips140.Aes.newBlockCipher key) ++ "|" ++ outlined
