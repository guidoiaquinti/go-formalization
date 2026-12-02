import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Internal.Fips140.Aes.CbcEncrypterSetIV

open GoLean.Crypto.Internal.Fips140.Aes

def main : IO Unit := runTuple fun row => do
  let 16 :: raw := row | throw (IO.userError "expected fixed IV length")
  let bytes ← raw.mapM (wordInput 8)
  let current := (bytes.take 16).toArray
  if fits : current.size = 16 then
    let iv : Vector (BitVec 8) 16 := ⟨current, fits⟩
    let input := bytes.drop 16
    let render (result : Bool × List (BitVec 8)) :=
      (if result.1 then "panic|" else "ok|") ++
        String.intercalate "," (result.2.map (fun b => toString b.toNat))
    return render (cbcEncrypterSetIV iv input) ++ ";" ++ render (cbcDecrypterSetIV iv input)
  else
    throw (IO.userError "expected a 16-byte IV")
