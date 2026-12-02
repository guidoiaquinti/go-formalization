import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Internal.Fips140.Aes.NewCBCEncrypter

open GoLean.Crypto.Internal.Fips140.Aes

def main : IO Unit := runTuple fun row => do
  let present :: raw := row | throw (IO.userError "expected receiver and IV")
  let bytes ← raw.mapM (wordInput 8)
  let current := (bytes.take 16).toArray
  if fits : current.size = 16 then
    let block := if present = 0 then none else some (bytes.drop 16)
    let iv : Vector (BitVec 8) 16 := ⟨current, fits⟩
    let render (result : Option (List (BitVec 8) × Vector (BitVec 8) 16)) :=
      match result with
      | none => "panic"
      | some (state, stored) =>
        String.intercalate "," ((stored.toList ++ state).map (fun b => toString b.toNat))
    return render (newCBCEncrypter block iv) ++ ";" ++ render (newCBCDecrypter block iv)
  else
    throw (IO.userError "expected a 16-byte IV")
